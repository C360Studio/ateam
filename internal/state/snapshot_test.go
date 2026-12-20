package state

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// snapshotRepo creates a repository on branch with one commit and returns its path and a git runner.
func snapshotRepo(t *testing.T, branch string) (string, func(dir string, args ...string) string) {
	t.Helper()
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	root := filepath.Join(t.TempDir(), "repo")
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v in %s: %v: %s", args, dir, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(filepath.Dir(root), "init", "-q", "-b", branch, root)
	git(root, "commit", "-q", "--allow-empty", "-m", "init")
	return root, git
}

func snapshotWorktree(t *testing.T, gs GitStatus, branch string) Worktree {
	t.Helper()
	for _, wt := range gs.Worktrees {
		if wt.Branch == branch {
			return wt
		}
	}
	t.Fatalf("no worktree on %s in %+v", branch, gs.Worktrees)
	return Worktree{}
}

// corruptIndex overwrites dir's index so git status exits non-zero while log and worktree list still work.
func corruptIndex(t *testing.T, git func(string, ...string) string, dir string) {
	t.Helper()
	index := git(dir, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err := os.WriteFile(index, []byte("not an index"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A git status that errors must read as unknown in a linked worktree and as dirty in the checkout itself,
// never as clean (#461).
// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
// spec: openspec/specs/harness/spec.md#Requirement: Durable shared state and five-field handoff
func TestSnapshotGitErroringStatusIsNotClean(t *testing.T) {
	clearAgentSessionEnv(t)
	root, git := snapshotRepo(t, "main")
	wtPath := filepath.Join(filepath.Dir(root), "claude-done")
	git(root, "worktree", "add", "-q", "-b", "claude/done", wtPath, "main")
	head := git(wtPath, "rev-parse", "--short=7", "HEAD")
	corruptIndex(t, git, wtPath)

	ctx := context.Background()
	gs := SnapshotGit(ctx, root)
	if gs.Dirty || len(gs.DirtyFiles) != 0 {
		t.Fatalf("root with a good index: Dirty=%v DirtyFiles=%v, want clean", gs.Dirty, gs.DirtyFiles)
	}
	wt := snapshotWorktree(t, gs, "claude/done")
	if wt.Dirty != nil {
		t.Fatalf("worktree with a corrupt index: Dirty=%v, want nil (unknown)", *wt.Dirty)
	}
	if main := snapshotWorktree(t, gs, "main"); main.Dirty == nil || *main.Dirty {
		t.Fatalf("main working tree with a good index: Dirty=%v, want &false", main.Dirty)
	}

	st := defaultState()
	st.Git = gs
	st.CurrentAgent = "claude"
	st.Cards = []BoardCard{{ID: "GH-PR-1", Number: 1, Type: "pr", Column: "done", Merged: true, Branch: "claude/done", HeadSHA: head}}
	if remove, reason := st.PruneVerdict(wt, "claude", root, false); remove || reason != "dirty state unknown" {
		t.Fatalf("PruneVerdict = (%v, %q), want (false, %q)", remove, reason, "dirty state unknown")
	}
	summary := BuildPickupSummary(st)
	if want := "- claude/done (head=" + wt.Head + ", dirty=unknown, "; !strings.Contains(summary, want) {
		t.Fatalf("pickup summary missing %q:\n%s", want, summary)
	}
	if strings.Contains(summary, "prune candidate") {
		t.Fatalf("pickup offers a worktree of unknown state for prune:\n%s", summary)
	}

	corruptIndex(t, git, root)
	gs = SnapshotGit(ctx, root)
	if !gs.Dirty || len(gs.DirtyFiles) != 1 || !strings.HasPrefix(gs.DirtyFiles[0], "git status failed: ") {
		t.Fatalf("root with a corrupt index: Dirty=%v DirtyFiles=%q, want dirty with one \"git status failed: \" entry", gs.Dirty, gs.DirtyFiles)
	}
	if main := snapshotWorktree(t, gs, "main"); main.Dirty != nil {
		t.Fatalf("main working tree with a corrupt index: Dirty=%v, want nil (unknown)", *main.Dirty)
	}
}

// With default_branch unset, a master repository counts ahead/behind against master, not a missing main (#461).
// spec: openspec/specs/harness/spec.md#Requirement: Committed team settings file
func TestSnapshotGitAheadCountsAgainstMaster(t *testing.T) {
	root, git := snapshotRepo(t, "master")
	ahead := filepath.Join(filepath.Dir(root), "claude-ahead")
	git(root, "worktree", "add", "-q", "-b", "claude/ahead", ahead, "master")
	git(ahead, "commit", "-q", "--allow-empty", "-m", "one")
	git(ahead, "commit", "-q", "--allow-empty", "-m", "two")
	git(root, "worktree", "add", "-q", "-b", "claude/landed", filepath.Join(filepath.Dir(root), "claude-landed"), "master")

	gs := SnapshotGit(context.Background(), root)
	if wt := snapshotWorktree(t, gs, "claude/ahead"); wt.AheadCount != 2 || wt.BehindCount != 0 || wt.MergedIntoMain {
		t.Fatalf("claude/ahead: ahead=%d behind=%d merged=%v, want 2, 0, false", wt.AheadCount, wt.BehindCount, wt.MergedIntoMain)
	}
	if wt := snapshotWorktree(t, gs, "claude/landed"); wt.AheadCount != 0 || !wt.MergedIntoMain {
		t.Fatalf("claude/landed: ahead=%d merged=%v, want 0, true", wt.AheadCount, wt.MergedIntoMain)
	}

	// A configured default branch is the only base: trunk is one commit past master, so claude/ahead-trunk is one
	// ahead of trunk and would read two against master.
	git(root, "branch", "trunk", "master")
	trunkWT := filepath.Join(filepath.Dir(root), "claude-ahead-trunk")
	git(root, "worktree", "add", "-q", "-b", "claude/ahead-trunk", trunkWT, "trunk")
	git(trunkWT, "commit", "-q", "--allow-empty", "-m", "on trunk")
	git(root, "branch", "-f", "trunk", "claude/ahead-trunk")
	git(trunkWT, "commit", "-q", "--allow-empty", "-m", "past trunk")
	if err := os.MkdirAll(filepath.Join(root, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".agents", "ateam.json"), []byte(`{"version":1,"default_branch":"trunk"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	gs = SnapshotGit(context.Background(), root)
	if wt := snapshotWorktree(t, gs, "claude/ahead-trunk"); wt.AheadCount != 1 {
		t.Fatalf("claude/ahead-trunk with default_branch trunk: ahead=%d, want 1", wt.AheadCount)
	}
}

// Prune run from a linked worktree keeps the main working tree on a merged agent branch (#461).
// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneKeepsTheMainWorkingTree(t *testing.T) {
	clearAgentSessionEnv(t)
	root, git := snapshotRepo(t, "main")
	git(root, "checkout", "-q", "-b", "claude/m")
	linked := filepath.Join(filepath.Dir(root), "claude-other")
	git(root, "worktree", "add", "-q", "-b", "claude/other", linked, "main")
	git(root, "branch", "-f", "main", git(root, "commit-tree", "-p", "main", "-m", "main moves on", "main^{tree}"))
	git(linked, "commit", "-q", "--allow-empty", "-m", "wip")

	ctx := context.Background()
	st, err := Refresh(ctx, linked, false)
	if err != nil {
		t.Fatal(err)
	}
	st.CurrentAgent = "claude"
	// A clean root, so the only thing keeping it is that it is the main working tree.
	if wt := snapshotWorktree(t, st.Git, "claude/m"); !wt.MergedIntoMain || wt.Dirty == nil || *wt.Dirty {
		t.Fatalf("root on claude/m should read clean and merged into main, got %+v", wt)
	}
	before := git(root, "worktree", "list", "--porcelain")
	var out bytes.Buffer
	if Prune(ctx, linked, st, "claude", false, false, nil, &out) {
		t.Fatalf("prune reported a failure:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "kept claude/m: main working tree\n") {
		t.Fatalf("prune output:\n%s", out.String())
	}
	if after := git(root, "worktree", "list", "--porcelain"); after != before {
		t.Fatalf("prune changed worktrees:\n%s\nwant\n%s", after, before)
	}
	if git(root, "branch", "--show-current") != "claude/m" {
		t.Fatal("the main working tree's branch changed")
	}
	if summary := BuildPickupSummary(st); strings.Contains(summary, "prune candidate") {
		t.Fatalf("pickup offers the main working tree for prune:\n%s", summary)
	}
}
