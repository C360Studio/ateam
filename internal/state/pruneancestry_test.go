package state

import (
	"bytes"
	"context"
	"maps"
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
				targetSources["saved"](t, root, p.old)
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
						targetSources["saved"](t, root, p.new)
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
	trunk := func(t *testing.T, root string) {
		runGit(t, root, "branch", "-m", "trunk")
		if err := os.MkdirAll(filepath.Join(root, ".agents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, ".agents", "ateam.json"), []byte(`{"version":1,"default_branch":"trunk"}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name   string
		before func(t *testing.T, root string)
		pr     string // "", "merged" at the head, "older" merged at another head, "headless", or how its head misspells it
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
		// Only the whole commit ID is proof: a forge's answer is not checked for its length (round 4).
		{"PR head is one character of the commit", nil, "first character", nil, "kept claude/x: moved since refresh"},
		{"PR head is all but one character of the commit", nil, "one short", nil, "kept claude/x: moved since refresh"},
		{"PR head is longer than the commit", nil, "one over", nil, "kept claude/x: moved since refresh"},
		{"PR head in capitals", nil, "capitals", nil, "would remove claude/x: merged via #5"},
		{"PR merged at the head, a newer one at a part of it", nil, "newer part", nil, "would remove claude/x: merged via #8"},
		{"PR merged without a head, a newer one closed unmerged at the commit", noMain, "newer unmerged", nil, "kept claude/x: moved since refresh"},
		// A tag can be named as a branch's full ref, and git finds it where that branch does not exist (round 4).
		{"ancestor, main gone since", landed, "", func(t *testing.T, root string, _ *State) { noMain(t, root) }, "kept claude/x: moved since refresh"},
		{"ancestor, main gone since, a tag in its place", landed, "", func(t *testing.T, root string, _ *State) {
			noMain(t, root)
			runGit(t, root, "tag", "refs/heads/main", "topic")
		}, "kept claude/x: moved since refresh"},
		{"PR without a head, a tag in main's place", func(t *testing.T, root string) {
			landed(t, root)
			noMain(t, root)
			runGit(t, root, "tag", "refs/heads/main", "topic")
		}, "headless", nil, "kept claude/x: moved since refresh"},
		{"ancestor, tag in main's place at the refresh", func(t *testing.T, root string) {
			landed(t, root)
			noMain(t, root)
			runGit(t, root, "tag", "refs/heads/main", "topic")
		}, "", nil, "kept claude/x: no PR"},
		{"ancestor, a tag in main's place and master", func(t *testing.T, root string) {
			landed(t, root)
			runGit(t, root, "branch", "-m", "master")
			runGit(t, root, "tag", "refs/heads/main", "master~2")
		}, "", nil, "would remove claude/x: merged (ancestor of main)"},
		{"ancestor, tags beside main", func(t *testing.T, root string) {
			landed(t, root)
			runGit(t, root, "tag", "refs/heads/main", "main~2")
			runGit(t, root, "tag", "main", "main~2")
		}, "", nil, "would remove claude/x: merged (ancestor of main)"},
		{"not an ancestor, tags beside main", func(t *testing.T, root string) {
			tip := runGit(t, root, "commit-tree", "-p", "claude/x", "-m", "ahead", "claude/x^{tree}")
			runGit(t, root, "tag", "refs/heads/main", tip)
			runGit(t, root, "tag", "main", tip)
		}, "", nil, "kept claude/x: no PR"},
		{"ancestor of the configured branch", func(t *testing.T, root string) { landed(t, root); trunk(t, root) }, "", nil, "would remove claude/x: merged (ancestor of main)"},
		{"ancestor, the configured branch gone, a tag in its place", func(t *testing.T, root string) { landed(t, root); trunk(t, root) }, "", func(t *testing.T, root string, _ *State) {
			noMain(t, root)
			runGit(t, root, "tag", "refs/heads/trunk", "topic")
			runGit(t, root, "tag", "trunk", "topic")
		}, "kept claude/x: moved since refresh"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := startGiteaPair(t, "", "old", "", "new")
			root, work, _ := finishedCheckouts(t, p)
			pull, sha := p.oldPulls[0], runGit(t, work, "rev-parse", "HEAD")
			p.oldPulls = []map[string]any{pull}
			switch tc.pr {
			case "":
				p.oldPulls = nil
			case "older":
				pull["head"] = map[string]any{"ref": "claude/x", "sha": strings.Repeat("b", 40)}
			case "headless":
				pull["head"] = map[string]any{"ref": "claude/x"}
			case "first character":
				pull["head"] = map[string]any{"ref": "claude/x", "sha": sha[:1]}
			case "one short":
				pull["head"] = map[string]any{"ref": "claude/x", "sha": sha[:len(sha)-1]}
			case "one over":
				pull["head"] = map[string]any{"ref": "claude/x", "sha": sha + "0"}
			case "capitals":
				pull["head"] = map[string]any{"ref": "claude/x", "sha": strings.ToUpper(sha)}
			case "newer unmerged":
				p.oldPulls = append(p.oldPulls, map[string]any{"number": 8, "title": "x", "state": "closed", "head": pull["head"]})
				pull["head"] = map[string]any{"ref": "claude/x"}
			case "newer part":
				newer := maps.Clone(pull)
				newer["number"], newer["head"] = 8, map[string]any{"ref": "claude/x", "sha": sha[:7]}
				p.oldPulls = append(p.oldPulls, newer)
			}
			if tc.before != nil {
				tc.before(t, root)
			}
			targetSources["saved"](t, root, p.old)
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
