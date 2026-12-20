package state

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneVerdict(t *testing.T) {
	clean, dirty := false, true
	st := defaultState()
	st.Git.Branch, st.Git.HeadSHA = "claude/here", "9999999"
	// git lists the main working tree first (#461).
	st.Git.Worktrees = []Worktree{{Path: "/r", Branch: "claude/merged", Head: "aaaaaaa", Dirty: &clean}}
	st.Cards = []BoardCard{
		{ID: "GH-PR-1", Number: 1, Type: "pr", Column: "done", Merged: true, Branch: "claude/merged", HeadSHA: "aaaaaaa"},
		{ID: "GH-PR-2", Number: 2, Type: "pr", Column: "done", Merged: true, Branch: "claude/ahead", HeadSHA: "bbbbbbb"},
		{ID: "GH-PR-3", Number: 3, Type: "pr", Column: "in-review", Branch: "claude/open", HeadSHA: "ccccccc"},
		{ID: "GH-PR-4", Number: 4, Type: "pr", Column: "done", Merged: true, Branch: "codex/merged", HeadSHA: "ddddddd"},
		{ID: "GH-PR-5", Number: 5, Type: "pr", Column: "done", Merged: false, Branch: "claude/closed", HeadSHA: "eeeeeee"},
		{ID: "GH-PR-6", Number: 6, Type: "pr", Column: "done", Merged: true, Branch: "feature/x", HeadSHA: "fffffff"},
		{ID: "GT-PR-7", Number: 7, Type: "pr", Forge: "gitea", Column: "done", Merged: true, Branch: "claude/gitea", HeadSHA: "1111111"},
		{ID: "GH-PR-8", Number: 8, Type: "pr", Column: "done", Merged: false, Branch: "codex/x", HeadSHA: "2222222"},
		{ID: "GH-PR-9", Number: 9, Type: "pr", Column: "in-review", Branch: "codex/y", HeadSHA: "3333333"},
		{ID: "GH-PR-10", Number: 10, Type: "pr", Column: "done", Merged: true, Branch: "claude/here", HeadSHA: "9999999"},
	}
	cases := []struct {
		name   string
		wt     Worktree
		remove bool
		reason string
	}{
		{"merged via, clean, owned", Worktree{Path: "/r/a", Branch: "claude/merged", Head: "aaaaaaa", Dirty: &clean, AheadCount: 1}, true, "merged via #1"},
		{"gitea merged via", Worktree{Path: "/r/g", Branch: "claude/gitea", Head: "1111111", Dirty: &clean, AheadCount: 2}, true, "merged via #7"},
		{"ancestor of main", Worktree{Path: "/r/b", Branch: "claude/landed", Head: "5555555", Dirty: &clean, MergedIntoMain: true}, true, "merged (ancestor of main)"},
		{"dirty", Worktree{Path: "/r/a", Branch: "claude/merged", Head: "aaaaaaa", Dirty: &dirty, AheadCount: 1}, false, "dirty"},
		{"dirty unknown", Worktree{Path: "/r/a", Branch: "claude/merged", Head: "aaaaaaa", AheadCount: 1}, false, "dirty state unknown"},
		{"ahead of merged", Worktree{Path: "/r/c", Branch: "claude/ahead", Head: "0000000", Dirty: &clean, AheadCount: 3}, false, "ahead of merged #2"},
		{"open PR", Worktree{Path: "/r/d", Branch: "claude/open", Head: "ccccccc", Dirty: &clean, AheadCount: 1}, false, "open PR #3"},
		{"closed without merge", Worktree{Path: "/r/e", Branch: "claude/closed", Head: "eeeeeee", Dirty: &clean, AheadCount: 1}, false, "closed without merge (#5)"},
		{"no PR", Worktree{Path: "/r/f", Branch: "claude/wip", Head: "4444444", Dirty: &clean, AheadCount: 1}, false, "no PR"},
		{"another agent", Worktree{Path: "/r/h", Branch: "codex/merged", Head: "ddddddd", Dirty: &clean, AheadCount: 1}, false, "owned by codex"},
		{"no agent prefix", Worktree{Path: "/r/i", Branch: "feature/x", Head: "fffffff", Dirty: &clean, AheadCount: 1}, false, "no agent prefix (host-created branch)"},
		{"current checkout", Worktree{Path: "/r/j", Branch: "claude/here", Head: "9999999", Dirty: &clean, AheadCount: 1}, false, "current checkout"},
		{"current checkout by path", Worktree{Path: "/r/me", Branch: "claude/merged", Head: "aaaaaaa", Dirty: &clean, AheadCount: 1}, false, "current checkout"},
		{"default branch", Worktree{Path: "/r", Branch: "main", Head: "9999999", Dirty: &clean}, false, "default branch"},
		{"main working tree on a merged branch", Worktree{Path: "/r", Branch: "claude/merged", Head: "aaaaaaa", Dirty: &clean, AheadCount: 1}, false, "main working tree"},
		{"main working tree by another spelling", Worktree{Path: "/r/", Branch: "claude/merged", Head: "aaaaaaa", Dirty: &clean, AheadCount: 1}, false, "main working tree"},
		{"review of merged PR", Worktree{Path: "/r/.worktrees/claude-review-pr-6", Branch: "detached", Head: "fffffff", Dirty: &clean}, true, "review of closed PR #6"},
		{"review of closed PR with suffix", Worktree{Path: "/r/.worktrees/claude-review-pr-8-d850", Branch: "", Head: "2222222", Dirty: &clean}, true, "review of closed PR #8"},
		{"review of open PR", Worktree{Path: "/r/.worktrees/claude-review-pr-9", Branch: "detached", Head: "3333333", Dirty: &clean}, false, "review of open PR #9"},
		{"review of uncached PR", Worktree{Path: "/r/.worktrees/claude-review-pr-99", Branch: "detached", Head: "3333333", Dirty: &clean}, false, "head is not PR #99's head in the forge cache"},
		{"review with a commit past the PR head", Worktree{Path: "/r/.worktrees/claude-review-pr-6", Branch: "detached", Head: "7777777", Dirty: &clean}, false, "head is not PR #6's head in the forge cache"},
		{"another agent's review", Worktree{Path: "/r/.worktrees/codex-review-pr-6", Branch: "detached", Head: "fffffff", Dirty: &clean}, false, "owned by codex"},
		{"dirty review", Worktree{Path: "/r/.worktrees/claude-review-pr-6", Branch: "detached", Head: "fffffff", Dirty: &dirty}, false, "dirty"},
		{"plain detached", Worktree{Path: "/r/.worktrees/scratch", Branch: "detached", Head: "fffffff", Dirty: &clean}, false, "detached"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			remove, reason := st.PruneVerdict(tc.wt, "claude", "/r/me", false)
			if remove != tc.remove || reason != tc.reason {
				t.Fatalf("PruneVerdict = (%v, %q), want (%v, %q)", remove, reason, tc.remove, tc.reason)
			}
		})
	}
	if remove, reason := st.PruneVerdict(cases[0].wt, "", "", false); remove || reason != "owned by claude" {
		t.Fatalf("unresolved caller: PruneVerdict = (%v, %q), want (false, %q)", remove, reason, "owned by claude")
	}

	st.CurrentAgent = "claude"
	st.Git.Worktrees = []Worktree{{Path: "/r", Branch: "main", Head: "9999999", Dirty: &clean}, cases[0].wt, cases[3].wt}
	summary := BuildPickupSummary(st)
	for _, want := range []string{
		"- claude/merged (head=aaaaaaa, dirty=false, ahead=1, merged via #1, prune candidate)\n",
		"- claude/merged (head=aaaaaaa, dirty=true, ahead=1, merged via #1)\n",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("pickup summary missing %q:\n%s", want, summary)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneKeepsTheCoordinatorWorktree(t *testing.T) {
	clean := false
	st := defaultState()
	st.Git.Branch, st.Git.HeadSHA = "claude/here", "9999999"
	merged := []BoardCard{{ID: "GH-PR-1", Number: 1, Type: "pr", Column: "done", Merged: true, Branch: "claude/coordinator", HeadSHA: "aaaaaaa"}}
	// main has moved past the coordinator's head, so git alone reads it merged (#445).
	ancestor := Worktree{Path: "/r/.worktrees/claude-coordinator", Branch: "claude/coordinator", Head: "5555555", Dirty: &clean, BehindCount: 1, MergedIntoMain: true}
	viaPR := Worktree{Path: "/r/.worktrees/claude-coordinator", Branch: "claude/coordinator", Head: "aaaaaaa", Dirty: &clean, AheadCount: 1}
	lookalike := Worktree{Path: "/r/.worktrees/claude-coordinator-docs", Branch: "claude/coordinator-docs", Head: "5555555", Dirty: &clean, MergedIntoMain: true}
	const kept = "coordinator worktree; pass --force once the run has ended"
	for _, tc := range []struct {
		name   string
		wt     Worktree
		cards  []BoardCard
		force  bool
		remove bool
		reason string
	}{
		{"ancestor of main", ancestor, nil, false, false, kept},
		{"merged via a PR", viaPR, merged, false, false, kept},
		{"ancestor of main with --force", ancestor, nil, true, true, "merged (ancestor of main)"},
		{"merged via a PR with --force", viaPR, merged, true, true, "merged via #1"},
		{"a topic that only starts with coordinator", lookalike, nil, false, true, "merged (ancestor of main)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st.Cards = tc.cards
			remove, reason := st.PruneVerdict(tc.wt, "claude", "/r/me", tc.force)
			if remove != tc.remove || reason != tc.reason {
				t.Fatalf("PruneVerdict = (%v, %q), want (%v, %q)", remove, reason, tc.remove, tc.reason)
			}
		})
	}

	st.CurrentAgent, st.Cards = "claude", nil
	st.Git.Worktrees = []Worktree{{Path: "/r", Branch: "main", Head: "9999999", Dirty: &clean}, ancestor}
	summary := BuildPickupSummary(st)
	if want := "- claude/coordinator (head=5555555, dirty=false, ahead=0, merged (ancestor of main))\n"; !strings.Contains(summary, want) {
		t.Fatalf("pickup summary missing %q (the label stays, the prune hint goes):\n%s", want, summary)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneRemovesOnlyOwnedFinishedWorktrees(t *testing.T) {
	clearAgentSessionEnv(t)
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	base := t.TempDir()
	origin, root, other := filepath.Join(base, "origin.git"), filepath.Join(base, "repo"), filepath.Join(base, "other")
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
	git(base, "init", "-q", "--bare", "-b", "main", origin)
	git(base, "init", "-q", "-b", "main", root)
	git(root, "commit", "-q", "--allow-empty", "-m", "init")
	git(root, "remote", "add", "origin", origin)
	git(root, "push", "-q", "origin", "main")

	wtPath := func(name string) string { return filepath.Join(root, ".worktrees", name) }
	branchWorktree := func(name, branch string) string {
		git(root, "worktree", "add", "-q", "-b", branch, wtPath(name), "main")
		git(wtPath(name), "commit", "-q", "--allow-empty", "-m", branch)
		git(wtPath(name), "push", "-q", "origin", branch)
		return git(wtPath(name), "rev-parse", "HEAD")
	}
	mergedHead := branchWorktree("claude-merged", "claude/merged")
	dirtyHead := branchWorktree("claude-dirty", "claude/dirty")
	codexHead := branchWorktree("codex-merged", "codex/merged")
	aheadHead := branchWorktree("claude-ahead", "claude/ahead")
	movedHead := branchWorktree("claude-moved", "claude/moved")
	giteaHead := branchWorktree("claude-gitea", "claude/gitea")
	git(wtPath("claude-ahead"), "commit", "-q", "--allow-empty", "-m", "after merge")
	if err := os.WriteFile(filepath.Join(wtPath("claude-dirty"), "wip.txt"), []byte("wip"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Someone else pushed to claude/moved after the PR merged; the remote branch must survive.
	git(base, "clone", "-q", "-b", "claude/moved", origin, other)
	git(other, "commit", "-q", "--allow-empty", "-m", "late push")
	git(other, "push", "-q", "origin", "claude/moved")
	git(root, "worktree", "add", "-q", "--detach", wtPath("claude-review-pr-7-d850"), "main")
	reviewedHead := git(root, "rev-parse", "main")

	ctx := context.Background()
	st, err := Refresh(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}
	st.Cards = []BoardCard{
		{ID: "GH-PR-1", Number: 1, Type: "pr", Column: "done", Merged: true, Branch: "claude/merged", HeadSHA: mergedHead},
		{ID: "GH-PR-2", Number: 2, Type: "pr", Column: "done", Merged: true, Branch: "claude/dirty", HeadSHA: dirtyHead},
		{ID: "GH-PR-3", Number: 3, Type: "pr", Column: "done", Merged: true, Branch: "codex/merged", HeadSHA: codexHead},
		{ID: "GH-PR-4", Number: 4, Type: "pr", Column: "done", Merged: true, Branch: "claude/ahead", HeadSHA: aheadHead},
		{ID: "GH-PR-5", Number: 5, Type: "pr", Column: "done", Merged: true, Branch: "claude/moved", HeadSHA: movedHead},
		{ID: "GT-PR-6", Number: 6, Type: "pr", Forge: "gitea", Column: "done", Merged: true, Branch: "claude/gitea", HeadSHA: giteaHead},
		{ID: "GH-PR-7", Number: 7, Type: "pr", Column: "done", Merged: true, Branch: "codex/reviewed", HeadSHA: reviewedHead},
	}
	st.ReconcileWorktrees()

	worktrees := func() string { return git(root, "worktree", "list", "--porcelain") }
	remoteRefs := func() string { return git(root, "ls-remote", "origin") }
	beforeWT, beforeRemote := worktrees(), remoteRefs()
	var dry bytes.Buffer
	if Prune(ctx, root, st, "claude", true, false, nil, &dry) {
		t.Fatalf("dry run reported a failure:\n%s", dry.String())
	}
	if worktrees() != beforeWT || remoteRefs() != beforeRemote {
		t.Fatalf("dry run changed worktrees or remote refs:\n%s", dry.String())
	}
	if !strings.Contains(dry.String(), "would remove claude/merged: merged via #1\n") {
		t.Fatalf("dry run output:\n%s", dry.String())
	}

	var out bytes.Buffer
	if Prune(ctx, root, st, "claude", false, false, nil, &out) {
		t.Fatalf("prune reported a failure:\n%s", out.String())
	}
	for _, want := range []string{
		"kept main: default branch\n",
		"removed claude/merged: merged via #1; deleted origin/claude/merged\n",
		"removed claude/gitea: merged via #6; deleted origin/claude/gitea\n",
		"removed claude/moved: merged via #5; kept origin/claude/moved, which moved to ",
		"removed claude-review-pr-7-d850: review of closed PR #7\n",
		"kept claude/dirty: dirty\n",
		"kept codex/merged: owned by codex\n",
		"kept claude/ahead: ahead of merged #4\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("prune output missing %q:\n%s", want, out.String())
		}
	}
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	for name, want := range map[string]bool{"claude-merged": false, "claude-gitea": false, "claude-moved": false, "claude-review-pr-7-d850": false, "claude-dirty": true, "codex-merged": true, "claude-ahead": true} {
		if exists(wtPath(name)) != want {
			t.Fatalf("worktree %s exists=%v, want %v", name, !want, want)
		}
	}
	locals := git(root, "branch", "--format=%(refname:short)")
	if strings.Contains(locals, "ateam-prune/") {
		t.Fatalf("a detached checkout's pin branch outlived its removal:\n%s", locals)
	}
	remotes := remoteRefs()
	for branch, want := range map[string]bool{"claude/merged": false, "claude/gitea": false, "claude/moved": false, "claude/dirty": true, "codex/merged": true, "claude/ahead": true} {
		if got := strings.Contains(locals+"\n", branch+"\n"); got != want {
			t.Fatalf("local branch %s present=%v, want %v:\n%s", branch, got, want, locals)
		}
	}
	for branch, want := range map[string]bool{"claude/merged": false, "claude/gitea": false, "claude/moved": true, "claude/dirty": true, "codex/merged": true} {
		if got := strings.Contains(remotes, "refs/heads/"+branch+"\n") || strings.HasSuffix(remotes, "refs/heads/"+branch); got != want {
			t.Fatalf("remote branch %s present=%v, want %v:\n%s", branch, got, want, remotes)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneVerdictReviewPRNumberOnTwoForges(t *testing.T) {
	// The same PR number on GitHub (open) and Gitea (closed) must not let the closed one authorize removal (#246 review).
	clean := false
	wt := Worktree{Path: "/r/claude-review-pr-1", Branch: "detached", Head: "aaaaaaa", Dirty: &clean}
	gitea := BoardCard{ID: "GT-PR-1", Number: 1, Type: "pr", Forge: "gitea", Column: "done", Merged: true, HeadSHA: "bbbbbbb"}
	github := BoardCard{ID: "GH-PR-1", Number: 1, Type: "pr", Forge: "github", Column: "in-review", HeadSHA: "aaaaaaa"}
	for name, cards := range map[string][]BoardCard{"gitea first": {gitea, github}, "github first": {github, gitea}} {
		st := defaultState()
		st.Cards = cards
		if remove, reason := st.PruneVerdict(wt, "claude", "", false); remove || reason != "review of open PR #1" {
			t.Fatalf("%s: PruneVerdict = (%v, %q), want (false, %q)", name, remove, reason, "review of open PR #1")
		}
		// The review checked out aaaaaaa, then the still-open GitHub PR advanced past it while the Gitea PR closed at it.
		st.Cards = []BoardCard{gitea, github}
		st.Cards[0].HeadSHA, st.Cards[1].HeadSHA = "aaaaaaa", "ccccccc"
		if name == "github first" {
			st.Cards[0], st.Cards[1] = st.Cards[1], st.Cards[0]
		}
		if remove, reason := st.PruneVerdict(wt, "claude", "", false); remove || reason != "review of open PR #1" {
			t.Fatalf("%s, open PR advanced: PruneVerdict = (%v, %q), want (false, %q)", name, remove, reason, "review of open PR #1")
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPrunePreservesWorkAddedAfterRefresh(t *testing.T) {
	// Each scenario adds work between the refresh that approved a removal and the git step that would
	// lose it; the work must survive (#246 review).
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []string{"local commit after refresh", "branch moved after worktree removal", "remote push after ls-remote", "detached commit past the PR head", "detached commit after the live check", "local ref lock error"} {
		t.Run(scenario, func(t *testing.T) {
			clearAgentSessionEnv(t)
			for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
				t.Setenv(k, v)
			}
			git := func(dir string, args ...string) string {
				t.Helper()
				cmd := exec.Command(realGit, args...)
				cmd.Dir = dir
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("git %v: %v: %s", args, err, out)
				}
				return strings.TrimSpace(string(out))
			}
			base := t.TempDir()
			root, origin, other := filepath.Join(base, "repo"), filepath.Join(base, "origin.git"), filepath.Join(base, "other")
			wt := filepath.Join(base, "claude-review-pr-1")
			git(base, "init", "-q", "--bare", "-b", "main", origin)
			git(base, "init", "-q", "-b", "main", root)
			git(root, "commit", "-q", "--allow-empty", "-m", "init")
			git(root, "remote", "add", "origin", origin)
			git(root, "push", "-q", "origin", "main")
			git(root, "worktree", "add", "-q", "-b", "claude/topic", wt, "main")
			git(wt, "commit", "-q", "--allow-empty", "-m", "reviewed")
			prHead := git(wt, "rev-parse", "HEAD")
			git(wt, "push", "-q", "origin", "claude/topic")
			if scenario == "detached commit after the live check" {
				git(wt, "switch", "-q", "--detach")
			}
			if scenario == "detached commit past the PR head" {
				git(wt, "switch", "-q", "--detach")
				git(wt, "commit", "-q", "--allow-empty", "-m", "unpushed review work")
			}
			st, err := Refresh(context.Background(), root, false)
			if err != nil {
				t.Fatal(err)
			}
			st.Cards = []BoardCard{{ID: "GH-PR-1", Number: 1, Type: "pr", Column: "done", Merged: true, Branch: "claude/topic", HeadSHA: prHead}}
			st.ReconcileWorktrees()

			// A git wrapper on PATH injects the concurrent step at the exact point under test.
			wrap := func(trigger, inject string, before bool) {
				bin := filepath.Join(base, "bin")
				script := "#!/bin/sh\nif [ \"$1\" = \"" + trigger + "\" ]; then\n  \"$REAL_GIT\" \"$@\" > \"$SNAP\" 2>&1; rc=$?\n  { " + inject + "; } >/dev/null 2>&1 || exit 99\n  cat \"$SNAP\"; exit $rc\nfi\nexec \"$REAL_GIT\" \"$@\"\n"
				if before {
					script = "#!/bin/sh\nif [ \"$1\" = \"" + trigger + "\" ]; then\n  { " + inject + "; } >/dev/null 2>&1 || exit 99\nfi\nexec \"$REAL_GIT\" \"$@\"\n"
				}
				if err := os.MkdirAll(bin, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
				t.Setenv("REAL_GIT", realGit)
				t.Setenv("SNAP", filepath.Join(base, "snap"))
				t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			}
			switch scenario {
			case "local commit after refresh":
				git(wt, "commit", "-q", "--allow-empty", "-m", "unpushed work after refresh")
			case "branch moved after worktree removal":
				git(base, "clone", "-q", "-b", "claude/topic", origin, other)
				git(other, "commit", "-q", "--allow-empty", "-m", "later work")
				git(root, "fetch", "-q", other, "claude/topic")
				wrap("worktree", `"$REAL_GIT" -C "`+root+`" update-ref refs/heads/claude/topic FETCH_HEAD`, false)
			case "remote push after ls-remote":
				git(base, "clone", "-q", "-b", "claude/topic", origin, other)
				git(other, "commit", "-q", "--allow-empty", "-m", "concurrent remote work")
				wrap("ls-remote", `"$REAL_GIT" -C "`+other+`" push -q origin claude/topic`, false)
			case "detached commit after the live check":
				// Lands after every check prune makes, just before git worktree remove runs.
				wrap("worktree", `"$REAL_GIT" -C "`+wt+`" commit -q --allow-empty -m late && "$REAL_GIT" -C "`+wt+`" rev-parse HEAD > "`+filepath.Join(base, "late")+`"`, true)
			case "local ref lock error":
				if err := os.WriteFile(filepath.Join(root, ".git", "refs", "heads", "claude", "topic.lock"), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}

			var out bytes.Buffer
			failed := Prune(context.Background(), root, st, "claude", false, false, nil, &out)
			got := out.String()
			switch scenario {
			case "local commit after refresh", "detached commit past the PR head":
				if _, err := os.Stat(wt); err != nil || failed {
					t.Fatalf("worktree holding unpushed work was removed (failed=%v, stat %v):\n%s", failed, err, got)
				}
			case "branch moved after worktree removal":
				if git(root, "branch", "--list", "claude/topic") == "" || !strings.Contains(got, "kept branch claude/topic, which moved since refresh") {
					t.Fatalf("moved local branch was deleted:\n%s", got)
				}
			case "detached commit after the live check":
				late, err := os.ReadFile(filepath.Join(base, "late"))
				if err != nil {
					t.Fatalf("injection not reached: %v\n%s", err, got)
				}
				if git(root, "for-each-ref", "--contains", strings.TrimSpace(string(late))) == "" {
					t.Fatalf("commit made after the live check is no longer referenced:\n%s", got)
				}
			case "local ref lock error":
				if !failed || !strings.Contains(got, "failed claude/topic: worktree removed; git update-ref -d refs/heads/claude/topic: ") {
					t.Fatalf("a locked ref was reported as moved, not failed (failed=%v):\n%s", failed, got)
				}
			case "remote push after ls-remote":
				if git(root, "ls-remote", "origin", "refs/heads/claude/topic") == "" || !strings.Contains(got, "kept origin/claude/topic, which moved to ") {
					t.Fatalf("remote branch pushed after ls-remote was deleted (failed=%v):\n%s", failed, got)
				}
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneKeepsWorktreeAnotherSessionOccupies(t *testing.T) {
	// #263: every Claude session shares the claude/ prefix, so ownership alone lets one session remove the
	// finished worktree another is still standing in. #321: the same holds for a closed PR's review checkout.
	// #620: another session's lease lets a worktree go only when its process is proven exited in this host and
	// PID namespace, with or without --force; --force lifts only the coordinator rule, the handoff window and a
	// proven-exited lease's TTL.
	clearAgentSessionEnv(t)
	now := time.Now()
	alive := os.Getpid()
	exited := exitedPID(t)
	here, hereNS := processPlace()
	// No PID namespace has inode 0, so this differs from hereNS on Linux (where the init namespace is a real
	// inode such as pid:[4026531836]) and from the empty value elsewhere.
	const otherNS = "pid:[0]"
	// The dry run resolves each removable head to its full sha for the approve line, so it needs a real commit.
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	repo := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	fullOut, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	full := strings.TrimSpace(string(fullOut))
	short := full[:8]
	type lease struct {
		session  string
		pid      int
		lastSeen time.Duration
		host, ns string
		noAgent  bool
	}
	type handoff struct {
		session string
		age     time.Duration
	}
	at := func(session string, pid int, lastSeen time.Duration) *lease {
		return &lease{session: session, pid: pid, lastSeen: lastSeen, host: here, ns: hereNS}
	}
	elsewhere := func(host, ns string) *lease {
		return &lease{session: "other", pid: exited, lastSeen: 2 * time.Hour, host: host, ns: ns}
	}
	const (
		handoffReason = "session other handed off 5m ago; prune after 30m or pass --force"
		pastTTL       = "lease stale (past ttl); session unverified"
		live          = "lease live (pid alive within ttl); session unverified"
		removed       = "" // the worktree kind's finished label
	)
	cases := []struct {
		name     string
		caller   string
		lease    *lease
		badLease bool
		handoff  *handoff
		rootSlot bool   // the caller checkout's cache also holds the slot, with an older handoff
		badCache string // "malformed" or "dir": the worktree's state.json cannot be read as JSON
		prefix   bool   // reason ends in an error text that names a temp path, so match its start
		force    bool
		remove   bool
		forced   bool
		reason   string
	}{
		{name: "nothing recorded", caller: "me", remove: true, reason: removed},
		{name: "live lease from another session", caller: "me", lease: at("other", alive, time.Minute), reason: live},
		{name: "live pid past the ttl", caller: "me", lease: at("other", alive, 2*time.Hour), reason: "lease unknown (pid alive past ttl); session unverified"},
		{name: "exited pid within the ttl", caller: "me", lease: at("other", exited, 3*time.Minute), reason: "session other holds the lease (3m ago)"},
		{name: "exited pid past the ttl", caller: "me", lease: at("other", exited, 2*time.Hour), remove: true, reason: removed},
		{name: "no pid recorded", caller: "me", lease: at("other", 0, 2*time.Hour), reason: "lease unknown (no pid recorded); session unverified"},
		{name: "incomplete lease", caller: "me", lease: &lease{session: "other", pid: exited, lastSeen: 2 * time.Hour, host: here, ns: hereNS, noAgent: true}, reason: "lease unknown (lease incomplete); session unverified"},
		// Each of these three is removed by the base: the PID is absent here and the lease expired.
		{name: "expired lease from another host", caller: "me", lease: elsewhere("elsewhere", hereNS), reason: pastTTL},
		{name: "expired lease from another pid namespace", caller: "me", lease: elsewhere(here, otherNS), reason: pastTTL},
		{name: "expired lease with no recorded host", caller: "me", lease: elsewhere("", ""), reason: pastTTL},
		{name: "recent lease from another host", caller: "me", lease: &lease{session: "other", pid: exited, lastSeen: time.Minute, host: "elsewhere", ns: hereNS}, reason: "lease unknown (other host); session unverified"},
		{name: "unreadable lease", caller: "me", badLease: true, reason: "writer lease unreadable: ", prefix: true},
		{name: "fresh handoff from another session", caller: "me", handoff: &handoff{"other", 5 * time.Minute}, reason: handoffReason},
		{name: "fresh handoff whose slot the caller's cache also holds", caller: "me", handoff: &handoff{"other", 5 * time.Minute}, rootSlot: true, reason: handoffReason},
		{name: "old handoff from another session", caller: "me", handoff: &handoff{"other", 2 * time.Hour}, remove: true, reason: removed},
		{name: "caller's own live lease", caller: "me", lease: at("me", alive, time.Minute), remove: true, reason: removed},
		{name: "caller's own fresh handoff", caller: "me", handoff: &handoff{"me", 5 * time.Minute}, remove: true, reason: removed},
		{name: "unknown caller keeps a lease", lease: at("me", alive, time.Minute), reason: live},
		{name: "unknown caller keeps a handoff", handoff: &handoff{"me", 5 * time.Minute}, reason: "session me handed off 5m ago; prune after 30m or pass --force"},
		// A deletion guard fails closed: a cache that may hold a fresh handoff but cannot be read keeps the worktree.
		{name: "malformed handoff cache", caller: "me", badCache: "malformed", reason: "handoff cache unreadable: ", prefix: true},
		{name: "unreadable handoff cache", caller: "me", badCache: "dir", reason: "handoff cache unreadable: ", prefix: true},

		{name: "force with nothing recorded", caller: "me", force: true, remove: true, reason: removed},
		{name: "force past an exited pid within the ttl", caller: "me", lease: at("other", exited, 3*time.Minute), force: true, remove: true, forced: true, reason: removed},
		{name: "force past a fresh handoff", caller: "me", handoff: &handoff{"other", 5 * time.Minute}, force: true, remove: true, forced: true, reason: removed},
		{name: "force with the caller's own live lease", caller: "me", lease: at("me", alive, time.Minute), force: true, remove: true, reason: removed},
		{name: "force keeps a live lease", caller: "me", lease: at("other", alive, time.Minute), force: true, reason: live},
		{name: "force keeps an unknown lease", caller: "me", lease: at("other", alive, 2*time.Hour), force: true, reason: "lease unknown (pid alive past ttl); session unverified"},
		{name: "force keeps an expired lease from another host", caller: "me", lease: elsewhere("elsewhere", hereNS), force: true, reason: pastTTL},
		{name: "force keeps an expired lease from another pid namespace", caller: "me", lease: elsewhere(here, otherNS), force: true, reason: pastTTL},
		{name: "force keeps an expired lease with no recorded host", caller: "me", lease: elsewhere("", ""), force: true, reason: pastTTL},
		{name: "force keeps an unreadable lease", caller: "me", badLease: true, force: true, reason: "writer lease unreadable: ", prefix: true},
		{name: "force keeps an unreadable handoff cache", caller: "me", badCache: "dir", force: true, reason: "handoff cache unreadable: ", prefix: true},
	}
	kinds := []struct {
		name, dir, branch, slot, label string
		merged                         bool
		coordinator                    bool
	}{
		{name: "branch", dir: "claude-merged", branch: "claude/merged", slot: "claude/merged", label: "merged via #1"},
		{name: "review checkout", dir: "claude-review-pr-6", branch: "", slot: "HEAD", label: "review of closed PR #6"},
		{name: "coordinator", dir: "claude-coordinator", branch: "claude/coordinator", slot: "claude/coordinator", label: "merged (ancestor of main)", merged: true, coordinator: true},
	}
	clean, dirty := false, true
	for _, kind := range kinds {
		for _, tc := range cases {
			t.Run(kind.name+"/"+tc.name, func(t *testing.T) {
				wantRemove, wantForced, wantReason := tc.remove, tc.forced, tc.reason
				if wantReason == removed {
					wantReason = kind.label
				}
				if kind.coordinator {
					if !tc.force {
						// Without --force the coordinator rule keeps it before any lease is read.
						wantRemove, wantForced, wantReason = false, false, "coordinator worktree; pass --force once the run has ended"
					} else if wantRemove {
						wantForced = true
					}
				}
				dir := filepath.Join(t.TempDir(), kind.dir)
				if err := os.MkdirAll(filepath.Join(dir, ".ateam"), 0o755); err != nil {
					t.Fatal(err)
				}
				write := func(path string, v any) {
					t.Helper()
					data, err := json.Marshal(v)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, data, 0o644); err != nil {
						t.Fatal(err)
					}
				}
				st := defaultState()
				st.Git.Branch = "main"
				st.CurrentAgent, st.CurrentSessionID = "claude", tc.caller
				st.Cards = []BoardCard{
					{ID: "GH-PR-1", Number: 1, Type: "pr", Column: "done", Merged: true, Branch: "claude/merged", HeadSHA: full},
					{ID: "GH-PR-6", Number: 6, Type: "pr", Column: "done", Merged: true, Branch: "claude/x", HeadSHA: full},
				}
				if tc.lease != nil {
					agent := "claude"
					if tc.lease.noAgent {
						agent = ""
					}
					write(WriterLeasePath(dir), WriterLease{Agent: agent, SessionID: tc.lease.session, PID: tc.lease.pid, LastSeen: now.Add(-tc.lease.lastSeen), Host: tc.lease.host, PIDNamespace: tc.lease.ns})
				}
				if tc.badLease {
					if err := os.WriteFile(WriterLeasePath(dir), []byte(`{"agent": `), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				if tc.handoff != nil {
					h := &Handoff{Goal: "finish #1", Agent: "claude", SessionID: tc.handoff.session, Branch: kind.slot, UpdatedAt: now.Add(-tc.handoff.age)}
					write(CacheFilePath(dir), map[string]any{"handoffs": map[string]*Handoff{"claude@" + kind.slot: h}})
					if tc.rootSlot {
						old := *h
						old.UpdatedAt = now.Add(-2 * time.Hour)
						st.Handoffs = map[string]*Handoff{"claude@" + kind.slot: &old}
					}
				}
				switch tc.badCache {
				case "malformed":
					if err := os.WriteFile(CacheFilePath(dir), []byte(`{"handoffs": {"claude@claude/merged": `), 0o644); err != nil {
						t.Fatal(err)
					}
				case "dir":
					if err := os.MkdirAll(CacheFilePath(dir), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				matches := func(got string) bool {
					if tc.prefix && !wantRemove {
						return strings.HasPrefix(got, wantReason)
					}
					return got == wantReason
				}
				ahead := 1
				if kind.merged {
					ahead = 0
				}
				wt := Worktree{Path: dir, Branch: kind.branch, Head: short, Dirty: &clean, AheadCount: ahead, MergedIntoMain: kind.merged}
				remove, forced, reason := st.pruneVerdict(wt, "claude", "/r/me", tc.force)
				if remove != wantRemove || forced != wantForced || !matches(reason) {
					t.Fatalf("pruneVerdict = (%v, forced %v, %q), want (%v, forced %v, %q)", remove, forced, reason, wantRemove, wantForced, wantReason)
				}
				// Occupancy never overrides the dirty rule, with or without force.
				dirtyWT := wt
				dirtyWT.Dirty = &dirty
				if remove, reason := st.PruneVerdict(dirtyWT, "claude", "/r/me", true); remove || reason != "dirty" {
					t.Fatalf("forced dirty: PruneVerdict = (%v, %q), want (false, %q)", remove, reason, "dirty")
				}

				// Prune's dry run and pickup's label apply the same verdict; dry run with force shows what force removes.
				st.Git.Worktrees = []Worktree{{Path: "/r", Branch: "main", Head: "9999999", Dirty: &clean}, wt}
				var out bytes.Buffer
				if Prune(context.Background(), repo, st, "claude", true, tc.force, nil, &out) {
					t.Fatalf("dry run reported a failure:\n%s", out.String())
				}
				name := kind.branch
				if name == "" {
					name = kind.dir
				}
				wantOut := "kept main: default branch\nkept " + name + ": " + wantReason + "\n"
				if wantRemove {
					verb, flag := "would remove ", ""
					if wantForced {
						verb = "would remove (forced) "
					}
					if tc.force {
						flag = " --force"
					}
					wantOut = "kept main: default branch\n" + verb + name + ": " + wantReason + "\napprove: ateam state prune --agent 'claude'" + flag + " --only '" + name + "@" + full + "'\n"
				}
				if (tc.prefix && !wantRemove && !strings.HasPrefix(out.String(), strings.TrimSuffix(wantOut, "\n"))) || (!(tc.prefix && !wantRemove) && out.String() != wantOut) {
					t.Fatalf("dry run printed %q, want %q", out.String(), wantOut)
				}
				if !tc.force && kind.branch == "claude/merged" {
					candidate := strings.Contains(BuildPickupSummary(st), "merged via #1, prune candidate)")
					if candidate != wantRemove {
						t.Fatalf("pickup prune candidate = %v, want %v", candidate, wantRemove)
					}
				}
			})
		}
	}
}

// exitedPID returns the PID of a child that has exited and been reaped, so no process here holds it.
func exitedPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	if IsProcessAlive(pid) {
		t.Skipf("pid %d was reused before the test could use it", pid)
	}
	return pid
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneAndPickupStaleCacheAndWorktreeFallback(t *testing.T) {
	clearAgentSessionEnv(t)
	now := time.Now().UTC()
	clean := false

	t.Run("cache predating branch head reports PR unknown instead of no PR", func(t *testing.T) {
		st := defaultState()
		st.Forge = ForgeConfig{Provider: ForgeGitHub, Owner: "c360", Repo: "ateam"}
		st.BoardSyncedAt = now.Add(-15 * time.Minute)
		st.BoardSyncError = "gh issue list failed: signal: killed"
		st.Git.Branch, st.Git.HeadSHA = "main", "1111111"
		st.CurrentAgent = "claude"
		st.Git.Worktrees = []Worktree{
			{Path: "/r", Branch: "main", Head: "1111111", Dirty: &clean},
			{
				Path:            "/r/.worktrees/claude-new",
				Branch:          "claude/288-test-spec-citations",
				Head:            "aaaaaaa",
				HeadCommittedAt: now.Add(-5 * time.Minute),
				Dirty:           &clean,
				AheadCount:      1,
			},
			{
				Path:            "/r/.worktrees/claude-old",
				Branch:          "claude/older-than-cache",
				Head:            "bbbbbbb",
				HeadCommittedAt: now.Add(-30 * time.Minute),
				Dirty:           &clean,
				AheadCount:      1,
			},
		}

		removeNew, reasonNew := st.PruneVerdict(st.Git.Worktrees[1], "claude", "/r", false)
		if removeNew || reasonNew != "PR unknown (cache predates branch) (cache 15m)" {
			t.Fatalf("new branch PruneVerdict = (%v, %q), want (false, %q)", removeNew, reasonNew, "PR unknown (cache predates branch) (cache 15m)")
		}
		removeOld, reasonOld := st.PruneVerdict(st.Git.Worktrees[2], "claude", "/r", false)
		if removeOld || reasonOld != "no PR (cache 15m)" {
			t.Fatalf("old branch PruneVerdict = (%v, %q), want (false, %q)", removeOld, reasonOld, "no PR (cache 15m)")
		}

		var out bytes.Buffer
		if Prune(context.Background(), "/r", st, "claude", true, false, nil, &out) {
			t.Fatalf("Prune dry run failed:\n%s", out.String())
		}
		wantSyncWarn := "WARNING: Forge board sync failed (serving cached board, synced=" + st.BoardSyncedAt.Format(time.RFC3339) + "): gh issue list failed: signal: killed\n"
		for _, want := range []string{
			wantSyncWarn,
			"kept claude/288-test-spec-citations: PR unknown (cache predates branch) (cache 15m)\n",
			"kept claude/older-than-cache: no PR (cache 15m)\n",
		} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("prune output missing %q:\n%s", want, out.String())
			}
		}

		summary := BuildPickupSummary(st)
		if !strings.Contains(summary, "- claude/288-test-spec-citations (head=aaaaaaa, dirty=false, ahead=1, PR unknown (cache predates branch) (cache 15m))") {
			t.Fatalf("pickup summary missing PR unknown label:\n%s", summary)
		}
	})

	t.Run("linked worktree with newer forge cache supplies PR cards to main checkout", func(t *testing.T) {
		wtMergedDir := t.TempDir()
		wtOpenDir := t.TempDir()
		wtOlderDir := t.TempDir()
		wtStaleMtimeDir := t.TempDir()

		writeWTCache := func(dir string, syncedAt time.Time, card BoardCard) {
			wtSt := defaultState()
			wtSt.Forge = ForgeConfig{Provider: ForgeGitHub, Owner: "c360", Repo: "ateam"}
			wtSt.BoardSyncedAt = syncedAt
			wtSt.ForgeSyncedAt = map[ForgeProvider]time.Time{ForgeGitHub: syncedAt}
			wtSt.Cards = []BoardCard{card}
			if err := Save(dir, wtSt); err != nil {
				t.Fatal(err)
			}
		}
		writeWTCache(wtMergedDir, now.Add(-2*time.Minute), BoardCard{
			ID:      "GH-PR-289",
			Number:  289,
			Type:    "pr",
			Column:  "done",
			Merged:  true,
			Branch:  "claude/288-test-spec-citations",
			HeadSHA: "aaaaaaa",
			Forge:   "github",
		})
		writeWTCache(wtOpenDir, now.Add(-3*time.Minute), BoardCard{
			ID:      "GH-PR-290",
			Number:  290,
			Type:    "pr",
			Column:  "in-review",
			Merged:  false,
			Branch:  "claude/233-pin-alpha5",
			HeadSHA: "ccccccc",
			Forge:   "github",
		})
		// Linked cache older than main cache (newer file mtime because it was just saved, but older SyncedAtFor):
		// its stale open card must be ignored in favor of main's merged card.
		writeWTCache(wtOlderDir, now.Add(-2*time.Hour), BoardCard{
			ID:      "GH-PR-291",
			Number:  291,
			Type:    "pr",
			Column:  "in-review",
			Merged:  false,
			Branch:  "claude/older-linked-cache",
			HeadSHA: "ddddddd",
			Forge:   "github",
		})
		// Linked cache whose file mtime is older than main's sync timestamp: must be skipped by os.Stat without reading.
		writeWTCache(wtStaleMtimeDir, now.Add(-2*time.Hour), BoardCard{
			ID:      "GH-PR-292",
			Number:  292,
			Type:    "pr",
			Column:  "in-review",
			Merged:  false,
			Branch:  "claude/stale-mtime-cache",
			HeadSHA: "eeeeeee",
			Forge:   "github",
		})
		staleMtime := now.Add(-2 * time.Hour)
		if err := os.Chtimes(CacheFilePath(wtStaleMtimeDir), staleMtime, staleMtime); err != nil {
			t.Fatal(err)
		}

		readCounts := map[string]int{}
		origRead := readWorktreeCacheFile
		readWorktreeCacheFile = func(path string) ([]byte, error) {
			readCounts[filepath.Clean(path)]++
			return origRead(path)
		}
		t.Cleanup(func() { readWorktreeCacheFile = origRead })

		st := defaultState()
		st.Forge = ForgeConfig{Provider: ForgeGitHub, Owner: "c360", Repo: "ateam"}
		st.BoardSyncedAt = now.Add(-1 * time.Hour)
		st.ForgeSyncedAt = map[ForgeProvider]time.Time{ForgeGitHub: now.Add(-1 * time.Hour)}
		st.Git.Branch, st.Git.HeadSHA = "main", "1111111"
		st.CurrentAgent = "claude"
		// Main cache has a stale open card for claude/288-test-spec-citations (which merged in wtMergedDir's newer cache)
		// and newer merged cards for claude/older-linked-cache and claude/stale-mtime-cache.
		st.Cards = []BoardCard{
			{
				ID:      "GH-PR-289",
				Number:  289,
				Type:    "pr",
				Column:  "in-review",
				Merged:  false,
				Branch:  "claude/288-test-spec-citations",
				HeadSHA: "aaaaaaa",
				Forge:   "github",
			},
			{
				ID:      "GH-PR-291",
				Number:  291,
				Type:    "pr",
				Column:  "done",
				Merged:  true,
				Branch:  "claude/older-linked-cache",
				HeadSHA: "ddddddd",
				Forge:   "github",
			},
			{
				ID:      "GH-PR-292",
				Number:  292,
				Type:    "pr",
				Column:  "done",
				Merged:  true,
				Branch:  "claude/stale-mtime-cache",
				HeadSHA: "eeeeeee",
				Forge:   "github",
			},
		}
		st.Git.Worktrees = []Worktree{
			{Path: "/r", Branch: "main", Head: "1111111", Dirty: &clean},
			{
				Path:            wtMergedDir,
				Branch:          "claude/288-test-spec-citations",
				Head:            "aaaaaaa",
				HeadCommittedAt: now.Add(-10 * time.Minute),
				Dirty:           &clean,
				AheadCount:      1,
			},
			{
				Path:            wtOpenDir,
				Branch:          "claude/233-pin-alpha5",
				Head:            "ccccccc",
				HeadCommittedAt: now.Add(-10 * time.Minute),
				Dirty:           &clean,
				AheadCount:      1,
			},
			{
				Path:            wtOlderDir,
				Branch:          "claude/older-linked-cache",
				Head:            "ddddddd",
				HeadCommittedAt: now.Add(-10 * time.Minute),
				Dirty:           &clean,
				AheadCount:      1,
			},
			{
				Path:            wtStaleMtimeDir,
				Branch:          "claude/stale-mtime-cache",
				Head:            "eeeeeee",
				HeadCommittedAt: now.Add(-10 * time.Minute),
				Dirty:           &clean,
				AheadCount:      1,
			},
		}
		st.ReconcileWorktrees()
		if !st.Git.Worktrees[1].MergedIntoMain {
			t.Fatal("expected ReconcileWorktrees to mark claude/288-test-spec-citations MergedIntoMain=true from newer worktree cache")
		}
		removeMerged, reasonMerged := st.PruneVerdict(st.Git.Worktrees[1], "claude", "/r", false)
		if !removeMerged || reasonMerged != "merged via #289" {
			t.Fatalf("merged worktree PruneVerdict = (%v, %q), want (true, %q)", removeMerged, reasonMerged, "merged via #289")
		}
		removeOpen, reasonOpen := st.PruneVerdict(st.Git.Worktrees[2], "claude", "/r", false)
		if removeOpen || reasonOpen != "open PR #290" {
			t.Fatalf("open worktree PruneVerdict = (%v, %q), want (false, %q)", removeOpen, reasonOpen, "open PR #290")
		}
		removeOlderLinked, reasonOlderLinked := st.PruneVerdict(st.Git.Worktrees[3], "claude", "/r", false)
		if !removeOlderLinked || reasonOlderLinked != "merged via #291 (cache 1h)" {
			t.Fatalf("older linked cache worktree PruneVerdict = (%v, %q), want (true, %q)", removeOlderLinked, reasonOlderLinked, "merged via #291 (cache 1h)")
		}
		removeStaleMtime, reasonStaleMtime := st.PruneVerdict(st.Git.Worktrees[4], "claude", "/r", false)
		if !removeStaleMtime || reasonStaleMtime != "merged via #292 (cache 1h)" {
			t.Fatalf("stale mtime linked cache worktree PruneVerdict = (%v, %q), want (true, %q)", removeStaleMtime, reasonStaleMtime, "merged via #292 (cache 1h)")
		}

		summary := BuildPickupSummary(st)
		for _, want := range []string{
			"- claude/288-test-spec-citations (head=aaaaaaa, dirty=false, ahead=1, merged via #289, prune candidate)",
			"- claude/233-pin-alpha5 (head=ccccccc, dirty=false, ahead=1, open PR #290)",
			"- claude/older-linked-cache (head=ddddddd, dirty=false, ahead=1, merged via #291 (cache 1h), prune candidate)",
			"- claude/stale-mtime-cache (head=eeeeeee, dirty=false, ahead=1, merged via #292 (cache 1h), prune candidate)",
		} {
			if !strings.Contains(summary, want) {
				t.Fatalf("pickup summary missing %q:\n%s", want, summary)
			}
		}
		for _, dir := range []string{wtMergedDir, wtOpenDir, wtOlderDir} {
			p := filepath.Clean(CacheFilePath(dir))
			if got := readCounts[p]; got != 1 {
				t.Fatalf("expected linked cache %s to be read exactly once across ReconcileWorktrees + PruneVerdict + BuildPickupSummary, got %d", p, got)
			}
		}
		staleMtimePath := filepath.Clean(CacheFilePath(wtStaleMtimeDir))
		if got := readCounts[staleMtimePath]; got != 0 {
			t.Fatalf("expected stale-mtime linked cache %s to be skipped by os.Stat without reading, got %d reads", staleMtimePath, got)
		}
	})
}

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneCallerFromAntigravityShell(t *testing.T) {
	// #540: prune with no --agent inside agy resolved the caller as "agent" and kept every worktree.
	clearAgentSessionEnv(t)
	t.Setenv("ANTIGRAVITY_AGENT", "1")
	clean := false
	st := defaultState()
	st.Git.Branch = "main"
	st.Git.Worktrees = []Worktree{{Path: "/r", Branch: "main", Head: "9999999", Dirty: &clean}}
	st.Cards = []BoardCard{
		{ID: "GH-PR-1", Number: 1, Type: "pr", Column: "done", Merged: true, Branch: "agy/done", HeadSHA: "aaaaaaa"},
		{ID: "GH-PR-2", Number: 2, Type: "pr", Column: "done", Merged: true, Branch: "gemini/done", HeadSHA: "bbbbbbb"},
	}
	agyWT := Worktree{Path: "/r/.worktrees/agy-done", Branch: "agy/done", Head: "aaaaaaa", Dirty: &clean, AheadCount: 1}
	geminiWT := Worktree{Path: "/r/.worktrees/gemini-done", Branch: "gemini/done", Head: "bbbbbbb", Dirty: &clean, AheadCount: 1}

	who := ResolveActiveAgentForSession("", "", "", "main", nil)
	if who != "agy" {
		t.Fatalf("caller in an agy shell = %q, want agy", who)
	}
	if remove, reason := st.PruneVerdict(agyWT, who, "/r", false); !remove || reason != "merged via #1" {
		t.Fatalf("agy/done verdict = (%v, %q), want (true, %q)", remove, reason, "merged via #1")
	}
	if remove, reason := st.PruneVerdict(geminiWT, who, "/r", false); remove || reason != "owned by gemini" {
		t.Fatalf("gemini/done verdict = (%v, %q), want (false, %q)", remove, reason, "owned by gemini")
	}

	t.Setenv("ATEAM_AGENT", "codex")
	if who := ResolveActiveAgentForSession("", "", "", "main", nil); who != "codex" {
		t.Fatalf("caller with ATEAM_AGENT=codex in an agy shell = %q, want codex", who)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
func TestPruneOnlyRemovesTheApprovedPreview(t *testing.T) {
	// #620: a dry run and the run it approves judge two refreshes; the second must not remove what the first
	// kept, a worktree that moved, or one that became removable in between. Another session's expired lease from
	// another host keeps its worktree even when the approve line names it.
	clearAgentSessionEnv(t)
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	base := t.TempDir()
	origin, root := filepath.Join(base, "origin.git"), filepath.Join(base, "repo")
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
	git(base, "init", "-q", "--bare", "-b", "main", origin)
	git(base, "init", "-q", "-b", "main", root)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".ateam/\n.worktrees/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(root, "add", ".gitignore")
	git(root, "commit", "-q", "-m", "init")
	git(root, "remote", "add", "origin", origin)
	git(root, "push", "-q", "origin", "main")
	wtPath := func(name string) string { return filepath.Join(root, ".worktrees", name) }
	heads := map[string]string{}
	for _, name := range []string{"approved", "unnamed", "moved", "later", "elsewhere"} {
		branch := "claude/" + name
		git(root, "worktree", "add", "-q", "-b", branch, wtPath(name), "main")
		git(wtPath(name), "commit", "-q", "--allow-empty", "-m", branch)
		git(wtPath(name), "push", "-q", "origin", branch)
		heads[name] = git(wtPath(name), "rev-parse", "HEAD")
	}
	lease, err := json.Marshal(WriterLease{Agent: "claude", SessionID: "other", PID: exitedPID(t), LastSeen: time.Now().Add(-2 * time.Hour), Host: "another-host"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(wtPath("elsewhere"), ".ateam"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(WriterLeasePath(wtPath("elsewhere")), lease, 0o644); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	refresh := func(laterMerged bool) *State {
		t.Helper()
		st, err := Refresh(ctx, root, false)
		if err != nil {
			t.Fatal(err)
		}
		st.CurrentSessionID = "me"
		laterColumn := "in-review"
		if laterMerged {
			laterColumn = "done"
		}
		for i, name := range []string{"approved", "unnamed", "moved", "later", "elsewhere"} {
			column := "done"
			if name == "later" {
				column = laterColumn
			}
			st.Cards = append(st.Cards, BoardCard{ID: fmt.Sprintf("GH-PR-%d", i+1), Number: i + 1, Type: "pr", Column: column, Merged: column == "done", Branch: "claude/" + name, HeadSHA: heads[name]})
		}
		st.ReconcileWorktrees()
		return st
	}

	var preview bytes.Buffer
	if Prune(ctx, root, refresh(false), "claude", true, false, nil, &preview) {
		t.Fatalf("dry run failed:\n%s", preview.String())
	}
	wantApprove := "approve: ateam state prune --agent 'claude' --only 'claude/approved@" + heads["approved"] + "' --only 'claude/moved@" + heads["moved"] + "' --only 'claude/unnamed@" + heads["unnamed"] + "'\n"
	for _, want := range []string{"kept claude/later: open PR #4\n", "kept claude/elsewhere: lease stale (past ttl); session unverified\n", wantApprove} {
		if !strings.Contains(preview.String(), want) {
			t.Fatalf("dry run missing %q:\n%s", want, preview.String())
		}
	}

	// The owner approves a preview that left claude/unnamed out; then claude/moved gains a commit and PR #4 merges.
	git(wtPath("moved"), "commit", "-q", "--allow-empty", "-m", "after preview")
	git(wtPath("moved"), "push", "-q", "origin", "claude/moved")
	only := map[string]string{"claude/approved": heads["approved"], "claude/moved": heads["moved"], "claude/elsewhere": heads["elsewhere"]}
	st := refresh(true)
	st.Cards[2].HeadSHA = git(wtPath("moved"), "rev-parse", "HEAD") // its PR now shows the new head, so plain prune would remove it
	st.ReconcileWorktrees()
	var out bytes.Buffer
	if Prune(ctx, root, st, "claude", false, false, only, &out) {
		t.Fatalf("prune failed:\n%s", out.String())
	}
	for _, want := range []string{
		"removed claude/approved: merged via #1; deleted origin/claude/approved\n",
		"kept claude/unnamed: not in the approved preview\n",
		"kept claude/moved: moved since preview\n",
		"kept claude/later: not in the approved preview\n",
		"kept claude/elsewhere: lease stale (past ttl); session unverified\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("prune output missing %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "approve:") {
		t.Fatalf("a removal run printed an approve line:\n%s", out.String())
	}
	for name, want := range map[string]bool{"approved": false, "unnamed": true, "moved": true, "later": true, "elsewhere": true} {
		if _, err := os.Stat(wtPath(name)); (err == nil) != want {
			t.Fatalf("worktree %s exists=%v, want %v:\n%s", name, err == nil, want, out.String())
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Prune finished worktrees the caller owns
// spec: openspec/specs/harness/spec.md#Requirement: Clean-up skill
func TestApproveLineSurvivesTheShell(t *testing.T) {
	// #620 review: the cleanup skill and its host-refusal fallback run the command after "approve: " in a shell,
	// and git allows $, backticks, quotes and command separators in a branch name. Each name must reach ateam as
	// one literal argument, and nothing in it may run.
	const sha = "0123456789abcdef0123456789abcdef01234567"
	names := []string{
		"claude/topic",
		// Git refuses spaces, so each payload writes its marker file with a bare redirection.
		"claude/$(>pwned-subst)",
		"claude/`>pwned-backtick`",
		"claude/$HOME-and-${PATH}",
		"claude/it's-quoted",
		`claude/say-"hi"`,
		"claude/a;>pwned-semicolon",
		"claude/a&&>pwned-and|>pwned-pipe",
		"claude/'$(>pwned-in-quotes)'",
		"claude-review-pr-6",
	}
	for _, name := range names {
		if out, err := exec.Command("git", "check-ref-format", "--branch", name).CombinedOutput(); err != nil {
			t.Fatalf("fixture %q is not a git-legal branch name, so it proves nothing: %s", name, out)
		}
	}
	run := func(t *testing.T, force bool, names ...string) {
		t.Helper()
		items := make([]string, len(names))
		want := []string{"state", "prune", "--agent", "claude"}
		if force {
			want = append(want, "--force")
		}
		for i, name := range names {
			items[i] = name + "@" + sha
			want = append(want, "--only", name+"@"+sha)
		}
		var buf bytes.Buffer
		writeApproveLine(&buf, "claude", force, items)
		line := strings.TrimSuffix(buf.String(), "\n")
		command, ok := strings.CutPrefix(line, "approve: ")
		if !ok || strings.Contains(command, "\n") {
			t.Fatalf("approve line %q is not one command after the label", line)
		}
		// An argv-only stub stands in for ateam: it prints each argument on its own line and does nothing else.
		dir := t.TempDir()
		cmd := exec.Command("sh", "-c", `ateam() { for a in "$@"; do printf '%s\n' "$a"; done; }; `+command)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if entries, readErr := os.ReadDir(dir); readErr != nil || len(entries) != 0 {
			t.Fatalf("the command had side effects in %s: %v %v\ncommand: %s", dir, entries, readErr, command)
		}
		if err != nil {
			t.Fatalf("shell failed: %v\n%s\ncommand: %s", err, out, command)
		}
		got := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
		if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
			t.Fatalf("argv after the shell\n got %q\nwant %q\ncommand: %s", got, want, command)
		}
	}
	for _, force := range []bool{false, true} {
		// Each name alone, so one payload's quoting cannot mask another's, then all of them in one line.
		for _, name := range names {
			t.Run(fmt.Sprintf("force=%v/%s", force, name), func(t *testing.T) { run(t, force, name) })
		}
		t.Run(fmt.Sprintf("force=%v/all", force), func(t *testing.T) { run(t, force, names...) })
	}
}

func TestPruneReviewCheckoutRequiresExactFullCommitSHA(t *testing.T) {
	base := t.TempDir()
	origin := filepath.Join(base, "origin.git")
	root := filepath.Join(base, "repo")

	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGitInit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	runGitInit("init", "--bare", "-q", "-b", "main", origin)
	runGitInit("clone", "-q", origin, root)
	git(root, "config", "user.email", "test@example.com")
	git(root, "config", "user.name", "Test")
	git(root, "commit", "-q", "--allow-empty", "-m", "init")
	git(root, "push", "-q", "-u", "origin", "main")

	wtDir := filepath.Join(root, ".worktrees", "claude-review-pr-6")
	git(root, "worktree", "add", "-q", "--detach", wtDir, "main")
	fullHead := git(root, "rev-parse", "main")

	ctx := context.Background()
	st, err := Refresh(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		headSHA    string
		wantRemove bool
	}{
		{"one char prefix", fullHead[:1], false},
		{"one short", fullHead[:len(fullHead)-1], false},
		{"one over", fullHead + "0", false},
		{"exact full sha", fullHead, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st.Cards = []BoardCard{{
				ID:      "GH-PR-6",
				Number:  6,
				Type:    "pr",
				Column:  "done",
				HeadSHA: tc.headSHA,
				Merged:  true,
			}}
			st.ReconcileWorktrees()

			// Preview (dry-run) check
			var preview bytes.Buffer
			if Prune(ctx, root, st, "claude", true, false, nil, &preview) {
				t.Fatalf("dry-run prune failed:\n%s", preview.String())
			}
			wantDry := "kept claude-review-pr-6: head is not PR #6's head in the forge cache\n"
			if tc.wantRemove {
				wantDry = "would remove claude-review-pr-6: review of closed PR #6\n"
			}
			if !strings.Contains(preview.String(), wantDry) {
				t.Fatalf("dry-run output missing %q:\n%s", wantDry, preview.String())
			}

			// Real run check
			var out bytes.Buffer
			if Prune(ctx, root, st, "claude", false, false, nil, &out) {
				t.Fatalf("prune failed:\n%s", out.String())
			}
			_, statErr := os.Stat(wtDir)
			if tc.wantRemove && statErr == nil {
				t.Fatalf("worktree %s still exists after exact-SHA prune:\n%s", wtDir, out.String())
			}
			if !tc.wantRemove && statErr != nil {
				t.Fatalf("worktree %s was removed for partial SHA %q:\n%s", wtDir, tc.headSHA, out.String())
			}
		})
	}
}
