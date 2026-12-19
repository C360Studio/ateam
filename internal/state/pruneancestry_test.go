package state

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// wantPrune checks prune's line for claude/x in a dry run, then that a real run keeps or removes checkout and branch.
func wantPrune(t *testing.T, root, work string, st *State, line string) {
	t.Helper()
	removes := strings.HasPrefix(line, "would remove ")
	head := runGit(t, work, "rev-parse", "HEAD")
	var dry, done bytes.Buffer
	Prune(context.Background(), root, st, "claude", true, false, nil, &dry)
	if !strings.Contains(dry.String(), line+"\n") {
		t.Errorf("dry run prints %q, want %q", dry.String(), line)
	}
	if strings.Contains(dry.String(), "claude/x@"+head) != removes {
		t.Errorf("dry run names %s for approval: %v, want %v\n%s", head, !removes, removes, dry.String())
	}
	Prune(context.Background(), root, st, "claude", false, false, nil, &done)
	_, statErr := os.Stat(work)
	_, refErr := exec.Command("git", "-C", root, "rev-parse", "--verify", "--quiet", "refs/heads/claude/x").Output()
	if (statErr != nil) != removes || (refErr != nil) != removes {
		t.Errorf("after a real run checkout %v, branch %v; want removed %v\n%s", statErr, refErr, removes, done.String())
	}
}

// A commit made in the linked worktree while prune reads the forge, and recorded by a pickup that finishes meanwhile,
// must not inherit the merge of the head before it (#814, review round 3).
//
// spec: harness / Prune finished worktrees the caller owns
func TestPruneKeepsWorkCommittedDuringItsRead(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct{ history, kept, unchanged string }{
		{"old PR merged", "kept claude/x: ahead of merged #5", "would remove claude/x: merged via #5"},
		{"card gone", "kept claude/x: no PR", "would remove claude/x: merged (ancestor of main)"},
		{"target replaced", "kept claude/x: no PR", "would remove claude/x: merged (ancestor of main)"},
		{"never a PR", "kept claude/x: no PR", "would remove claude/x: merged (ancestor of main)"},
	} {
		for _, commits := range []bool{true, false} {
			t.Run(tc.history+map[bool]string{true: "/new commit", false: "/unchanged"}[commits], func(t *testing.T) {
				p := startGiteaPair(t, "", "old", "", "new")
				root, work, _ := finishedCheckouts(t, p)
				runGit(t, root, "merge", "-q", "--ff-only", "claude/x")
				runGit(t, root, "commit", "-q", "--allow-empty", "-m", "main moves on")
				merged := p.oldPulls[0]
				p.oldPulls = nil
				if tc.history != "never a PR" {
					p.oldPulls = []map[string]any{{"number": 5, "title": "x", "state": "open", "head": merged["head"]}}
				}
				targetSources["board"](t, root, p.old)
				if _, err := Sync(ctx, root, ForgeGitea); err != nil {
					t.Fatal(err)
				}
				pickup, err := RefreshWithBestEffortSync(ctx, root, 30*time.Second)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := Update(root, func(st *State) error {
					st.ForgeSyncedAt[ForgeGitea] = time.Now().Add(-time.Hour)
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				p.oldPulls = nil
				if tc.history == "old PR merged" {
					p.oldPulls = []map[string]any{merged}
				}
				ran := false
				during := func() {
					ran = true
					if commits {
						runGit(t, work, "commit", "-q", "--allow-empty", "-m", "new work")
					}
					if tc.history == "target replaced" {
						targetSources["board"](t, root, p.new)
					}
					ReconcilePickup(root, pickup, "claude", "")
				}
				p.onOldMilestones.Store(&during)
				st, err := RefreshWithBestEffortSync(ctx, root, 30*time.Second)
				if err != nil || !ran {
					t.Fatalf("refresh: %v, interleaved %v", err, ran)
				}
				st.ReconcileWorktrees()
				if wt := snapshotWorktree(t, st.Git, "claude/x"); !SameCommitSHA(wt.Head, runGit(t, work, "rev-parse", "HEAD")) {
					t.Fatalf("the cache holds %s, not the worktree's head", wt.Head)
				}
				want := tc.unchanged
				if commits {
					want = tc.kept
				}
				wantPrune(t, root, work, st, want)
			})
		}
	}
}

// The label rests on counts taken at the last refresh; prune asks git again about the commit it is about to remove.
//
// spec: harness / Prune finished worktrees the caller owns
func TestPruneAsksGitAgain(t *testing.T) {
	ctx := context.Background()
	// failing puts a git in front that fails one subcommand.
	failing := func(t *testing.T, subcommand string) {
		git, err := exec.LookPath("git")
		if err != nil {
			t.Fatal(err)
		}
		bin := t.TempDir()
		writeFake(t, filepath.Join(bin, "git"), "case \" $* \" in *' "+subcommand+" '*) exit 1;; esac\nexec '"+git+"' \"$@\"\n")
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	landed := func(t *testing.T, root string) {
		runGit(t, root, "merge", "-q", "--ff-only", "claude/x")
		runGit(t, root, "commit", "-q", "--allow-empty", "-m", "main moves on")
	}
	noMain := func(t *testing.T, root string) { runGit(t, root, "branch", "-m", "topic") }
	for _, tc := range []struct {
		name   string
		before func(t *testing.T, root string)
		pr     string // "", "merged" at the head, "older" merged at another head, "headless"
		after  func(t *testing.T, root string, st *State)
		line   string
	}{
		{"ancestor", landed, "", nil, "would remove claude/x: merged (ancestor of main)"},
		{"ancestor, main moved back since", landed, "", func(t *testing.T, root string, _ *State) {
			runGit(t, root, "update-ref", "refs/heads/main", "main~2")
		}, "kept claude/x: moved since refresh"},
		{"ancestor, main moved back and a pickup saw it", landed, "", func(t *testing.T, root string, st *State) {
			runGit(t, root, "update-ref", "refs/heads/main", "main~2")
			ReconcilePickup(root, st, "claude", "")
		}, "kept claude/x: no PR"},
		{"ancestor, git fails since", landed, "", func(t *testing.T, _ string, _ *State) { failing(t, "merge-base") }, "kept claude/x: moved since refresh"},
		{"ancestor, counts failed", func(t *testing.T, root string) { landed(t, root); failing(t, "rev-list") }, "", nil, "kept claude/x: no PR"},
		{"level with main", func(t *testing.T, root string) { runGit(t, root, "merge", "-q", "--ff-only", "claude/x") }, "", nil, "kept claude/x: no commits yet"},
		{"level with main, main checked out nowhere", func(t *testing.T, root string) {
			runGit(t, root, "merge", "-q", "--ff-only", "claude/x")
			runGit(t, root, "switch", "-q", "-c", "topic")
		}, "", nil, "kept claude/x: no PR"},
		{"PR merged at the head", nil, "merged", nil, "would remove claude/x: merged via #5"},
		{"PR merged at the head, no local main", noMain, "merged", nil, "would remove claude/x: merged via #5"},
		{"PR merged at another head", nil, "older", nil, "kept claude/x: ahead of merged #5"},
		{"PR merged at another head, ancestor", landed, "older", nil, "would remove claude/x: merged via #5"},
		{"PR merged at another head, ancestor, main moved back since", landed, "older", func(t *testing.T, root string, _ *State) {
			runGit(t, root, "update-ref", "refs/heads/main", "main~2")
		}, "kept claude/x: moved since refresh"},
		{"PR without a head, no local main", noMain, "headless", nil, "kept claude/x: moved since refresh"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := startGiteaPair(t, "", "old", "", "new")
			root, work, _ := finishedCheckouts(t, p)
			pull := p.oldPulls[0]
			p.oldPulls = []map[string]any{pull}
			switch tc.pr {
			case "":
				p.oldPulls = nil
			case "older":
				pull["head"] = map[string]any{"ref": "claude/x", "sha": strings.Repeat("b", 40)}
			case "headless":
				pull["head"] = map[string]any{"ref": "claude/x"}
			}
			if tc.before != nil {
				tc.before(t, root)
			}
			targetSources["board"](t, root, p.old)
			if _, err := Sync(ctx, root, ForgeGitea); err != nil {
				t.Fatal(err)
			}
			st, err := RefreshWithBestEffortSync(ctx, root, 30*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			st.ReconcileWorktrees()
			if tc.after != nil {
				tc.after(t, root, st)
			}
			wantPrune(t, root, work, st, tc.line)
		})
	}
}
