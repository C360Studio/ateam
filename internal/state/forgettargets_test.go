package state

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/review"
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.test"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// finishedCheckouts is a repository with a branch worktree, claude/x, and a review checkout of PR #6. Neither head is on
// main; p's old repository has merged PR #5 from the first and PR #6 at the second.
func finishedCheckouts(t *testing.T, p *giteaPair) (root, work, reviewed string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".ateam/\n.agents/\n.worktrees/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-q", "-m", "base")
	work, reviewed = filepath.Join(root, ".worktrees", "claude-x"), filepath.Join(root, ".worktrees", "claude-review-pr-6")
	runGit(t, root, "worktree", "add", "-q", "-b", "claude/x", work)
	runGit(t, root, "worktree", "add", "-q", "--detach", reviewed)
	pull := func(number int, branch, dir string) map[string]any {
		runGit(t, dir, "commit", "-q", "--allow-empty", "-m", branch)
		return map[string]any{"number": number, "title": branch, "state": "closed", "merged": true, "merged_at": "2026-12-01T00:00:00Z",
			"head": map[string]any{"ref": branch, "sha": runGit(t, dir, "rev-parse", "HEAD")}}
	}
	p.oldPulls = []map[string]any{pull(5, "claude/x", work), pull(6, "claude/y", reviewed)}
	return root, work, reviewed
}

const (
	pruneRemoves = "kept main: default branch\nwould remove claude-review-pr-6: review of closed PR #6\nwould remove claude/x: merged via #5"
	pruneKeeps   = "kept main: default branch\nkept claude-review-pr-6: head is not PR #6's head in the forge cache\nkept claude/x: no PR\n"
)

// pruneAfterSync runs what ateam state prune runs. It returns what that printed, less the warning a failed sync must
// print first, and whether the sync worked.
func pruneAfterSync(t *testing.T, root string, dryRun bool) (printed string, synced bool) {
	t.Helper()
	st, err := RefreshWithBestEffortSync(context.Background(), root, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	Prune(context.Background(), root, st, "claude", dryRun, false, nil, &out)
	if st.BoardSyncError == "" {
		return out.String(), true
	}
	warning, rest, _ := strings.Cut(out.String(), "\n")
	if !strings.HasPrefix(warning, "WARNING: Forge board sync failed") {
		t.Errorf("prune prints %q first after a failed sync, want the warning", warning)
	}
	return rest, false
}

func mustExist(t *testing.T, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if _, err := os.Stat(d); err != nil {
			t.Errorf("%s is gone: %v", filepath.Base(d), err)
		}
	}
}

// boardSyncButton publishes as the web board's sync does: under the target the board just saved, with no refresh first.
func boardSyncButton(root string) error {
	st, err := Load(root)
	if err != nil {
		return err
	}
	cards, err := SyncForgeBoard(context.Background(), root, st.Forge)
	if err != nil {
		return err
	}
	_, err = Update(root, func(cur *State) error { return cur.PublishForgeRead(st.Forge, false, cards, nil, nil) })
	return err
}

// Pull requests merged in the previous repository are no reason to remove anything once the checkout is pointed at
// another one, wherever it is configured, whichever command syncs, and whether or not that sync works (#814).
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestPruneIgnoresThePreviousRepository(t *testing.T) {
	for source, set := range targetSources {
		writers := maps.Clone(syncWriters)
		if source == "board" {
			writers["sync button"] = boardSyncButton
		}
		for writer, sync := range writers {
			for _, fails := range []bool{true, false} {
				if fails && writer != "best effort" {
					continue // a failed sync records nothing, whichever command ran it
				}
				name := source + "/" + writer + "/sync works"
				if fails {
					name = source + "/" + writer + "/sync fails"
				}
				t.Run(name, func(t *testing.T) {
					p := startGiteaPair(t, "", "old", "", "new")
					root, work, reviewed := finishedCheckouts(t, p)
					set(t, root, p.old)
					if got, _ := pruneAfterSync(t, root, true); !strings.HasPrefix(got, pruneRemoves) {
						t.Fatalf("before the switch prune prints %q, want %q", got, pruneRemoves)
					}
					set(t, root, p.new)
					p.newFails.Store(fails)
					if err := sync(root); (err != nil) != fails {
						t.Fatalf("sync of the new repository: %v, want failure %v", err, fails)
					}
					got, synced := pruneAfterSync(t, root, false)
					if got != pruneKeeps || synced == fails {
						t.Errorf("prune prints %q, synced %v; want %q, synced %v", got, synced, pruneKeeps, !fails)
					}
					mustExist(t, work, reviewed)
				})
			}
		}
	}
}

// Moving the committed settings to the other provider leaves the first one configured nowhere.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestPruneIgnoresARemovedProvider(t *testing.T) {
	p := startGiteaPair(t, "", "old", "", "new")
	root, work, reviewed := finishedCheckouts(t, p)
	targetSources["settings"](t, root, p.old)
	if got, _ := pruneAfterSync(t, root, true); !strings.HasPrefix(got, pruneRemoves) {
		t.Fatalf("before the switch prune prints %q, want %q", got, pruneRemoves)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	targetSources["settings"](t, root, ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "new"})
	if got, synced := pruneAfterSync(t, root, false); got != pruneKeeps || synced {
		t.Errorf("prune prints %q, synced %v; want %q after a failed sync", got, synced, pruneKeeps)
	}
	mustExist(t, work, reviewed)
}

// A linked worktree's own cache speaks for its branch only when it was read from this checkout's repository.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestLinkedCacheOfAnotherRepository(t *testing.T) {
	for _, tc := range []struct {
		name            string
		same, unlabeled bool
		want            string
	}{
		{"another repository", false, false, "no PR"},
		{"another repository, unlabelled cache", false, true, "no PR"},
		{"this repository", true, false, "merged via #5"},
		{"this repository, unlabelled cache", true, true, "merged via #5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := startGiteaPair(t, "", "old", "", "new")
			root, work, _ := finishedCheckouts(t, p)
			pulls, ours := p.oldPulls, p.new
			if tc.same {
				ours = p.old
			}
			// This checkout synced first, when its repository had no pull request for the branch.
			p.oldPulls = nil
			targetSources["settings"](t, root, ours)
			if _, err := Sync(context.Background(), root, ForgeGitea); err != nil {
				t.Fatal(err)
			}
			p.oldPulls = pulls
			targetSources["settings"](t, work, p.old)
			if _, err := Sync(context.Background(), work, ForgeGitea); err != nil {
				t.Fatal(err)
			}
			if tc.unlabeled {
				if _, err := Update(work, func(st *State) error { st.ForgeSyncTarget = nil; return nil }); err != nil {
					t.Fatal(err)
				}
			}
			st, err := Refresh(context.Background(), root, false)
			if err != nil {
				t.Fatal(err)
			}
			for _, wt := range st.Git.Worktrees {
				if wt.Branch == "claude/x" {
					if got := st.WorktreePRStatus(wt); got != tc.want {
						t.Errorf("label = %q, want %q", got, tc.want)
					}
					if remove, why := st.PruneVerdict(wt, "claude", "", false); remove != tc.same {
						t.Errorf("prune verdict = %v (%s), want %v", remove, why, tc.same)
					}
					return
				}
			}
			t.Fatal("the branch worktree is not listed")
		})
	}
}

// What is forgotten, and what stays, for one provider's label against its configured target.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestForgetOtherTargets(t *testing.T) {
	gitea := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://gitea.example.test", Owner: "o", Repo: "r"}
	github := ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com", Owner: "o", Repo: "r"}
	now := time.Now().UTC()
	for _, tc := range []struct {
		name    string
		label   string
		forges  []ForgeConfig
		noTimes bool
		want    string
	}{
		{"same repository", "gitea|https://gitea.example.test|o|r", []ForgeConfig{gitea, github}, false, "ATEAM-1 GT-1 GT-PR-2 GH-PR-3"},
		{"unlabelled", "", []ForgeConfig{gitea, github}, false, "ATEAM-1 GT-1 GT-PR-2 GH-PR-3"},
		{"spelled in another case", "gitea|https://gitea.example.test|o|r", []ForgeConfig{{Provider: ForgeGitea, BaseURL: "https://GITEA.example.test/", Owner: "O", Repo: "R"}, github}, false, "ATEAM-1 GT-1 GT-PR-2 GH-PR-3"},
		{"another repository", "gitea|https://gitea.example.test|o|old", []ForgeConfig{gitea, github}, false, "ATEAM-1 GH-PR-3"},
		{"another repository, no sync times", "gitea|https://gitea.example.test|o|old", []ForgeConfig{gitea, github}, true, "ATEAM-1 GH-PR-3"},
		{"provider removed", "gitea|https://gitea.example.test|o|r", []ForgeConfig{github}, false, "ATEAM-1 GH-PR-3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := &State{Forge: github, Forges: tc.forges, ForgesConfigured: true, BoardSyncedAt: now,
				ForgeSyncedAt:   map[ForgeProvider]time.Time{ForgeGitea: now, ForgeGitHub: now},
				ForgeSyncTarget: map[ForgeProvider]string{ForgeGitHub: "github|https://api.github.com|o|r"},
				ForgeMilestones: map[ForgeProvider]*MilestoneSnapshot{ForgeGitea: {}, ForgeGitHub: {}},
				Cards: []BoardCard{{ID: "ATEAM-1", Type: "issue"}, {ID: "GT-1", Type: "issue", Forge: "gitea"},
					{ID: "GT-PR-2", Type: "pr", Forge: "gitea"}, {ID: "GH-PR-3", Type: "pr", Forge: "github"}}}
			if tc.label != "" {
				st.ForgeSyncTarget[ForgeGitea] = tc.label
			}
			if tc.noTimes {
				st.ForgeSyncedAt = nil
			}
			st.forgetOtherTargets()
			var ids []string
			for _, c := range st.Cards {
				ids = append(ids, c.ID)
			}
			if got := strings.Join(ids, " "); got != tc.want {
				t.Errorf("cards = %s, want %s", got, tc.want)
			}
			kept := strings.Contains(tc.want, "GT-")
			if _, ok := st.ForgeMilestones[ForgeGitea]; ok != kept || st.ForgeMilestones[ForgeGitHub] == nil {
				t.Errorf("milestones = %v, want gitea kept %v and github kept", st.ForgeMilestones, kept)
			}
			if st.ForgeSyncedAt[ForgeGitea].IsZero() == kept {
				t.Errorf("gitea synced at %v, want kept %v", st.ForgeSyncedAt[ForgeGitea], kept)
			}
			if _, ok := st.ForgeSyncTarget[ForgeGitea]; ok != (kept && tc.label != "") {
				t.Errorf("labels = %v, want gitea's kept %v", st.ForgeSyncTarget, kept && tc.label != "")
			}
			if !kept {
				// The provider may be the active one, whose missing time SyncedAtFor takes from BoardSyncedAt.
				st.Forge = gitea
				if got := st.SyncedAtFor(gitea); !got.IsZero() {
					t.Errorf("gitea reads as synced at %v after it was forgotten", got)
				}
			}
		})
	}
}

// The readers that look at cards by number, branch or provider need no check of their own: after the switch and one
// refresh the previous repository's cards are gone, although the new one cannot be read (#814).
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestReadersAfterATargetSwitch(t *testing.T) {
	p := startGiteaPair(t, "", "old", "", "new")
	root, work, _ := finishedCheckouts(t, p)
	open := filepath.Join(root, ".worktrees", "claude-z")
	runGit(t, root, "worktree", "add", "-q", "-b", "claude/z", open)
	runGit(t, open, "commit", "-q", "--allow-empty", "-m", "z")
	openHead := runGit(t, open, "rev-parse", "HEAD")
	p.oldPulls = append(p.oldPulls, map[string]any{"number": 8, "title": "z", "state": "open", "head": map[string]any{"ref": "claude/z", "sha": openHead}})
	mergedHead := runGit(t, work, "rev-parse", "HEAD")
	handoff := &Handoff{Goal: "Review PR #5", Branch: "claude/x"}

	readers := map[string]func(st *State) string{
		"pickup's worktree lines": func(st *State) string {
			var out []string
			for line := range strings.Lines(BuildPickupSummary(st)) {
				if strings.Contains(line, "- claude/") {
					out = append(out, strings.TrimSpace(line[strings.LastIndex(line, "ahead="):]))
				}
			}
			return strings.Join(out, " ")
		},
		"pickup's review requests": func(st *State) string {
			_, requests, found := strings.Cut(BuildPickupSummary(st), "Review requests: ")
			if !found {
				return "none"
			}
			return requests[:1]
		},
		"worktree sessions": func(st *State) string {
			for _, s := range WorktreeSessions(context.Background(), st, root) {
				if s.Branch == "claude/z" {
					return s.PRStatus + ", gate head " + s.GateHead
				}
			}
			return "not listed"
		},
		"handoff staleness": func(st *State) string {
			return strings.Join(st.handoffStaleReasonsAt(handoff, "claude/x", mergedHead), "; ")
		},
		"handoff label": func(st *State) string {
			return st.handoffPRLabel(&Handoff{Goal: "Polish docs", Branch: "claude/z"})
		},
		"commit statuses": func(st *State) string {
			clear(p.posted)
			if _, err := HandoffCommitStatuses(context.Background(), root, st, HandoffPost{Posted: true, Number: 8, HeadSHA: openHead}, Handoff{Goal: "g"}); err != nil {
				return err.Error()
			}
			if p.posted[StatusContextRecord] > 0 {
				return "review record posted"
			}
			if len(p.posted) == 0 {
				return "nothing posted"
			}
			return "no review record"
		},
		"board": func(st *State) string {
			snap, err := st.BoardView(BoardQuery{Scope: "all"})
			if err != nil {
				return err.Error()
			}
			var ids []string
			for _, c := range snap.Cards {
				ids = append(ids, c.ID)
			}
			return strings.Join(ids, " ")
		},
	}
	read := func(st *State) map[string]string {
		got := map[string]string{}
		for name, f := range readers {
			got[name] = f(st)
		}
		return got
	}
	check := func(when string, got, want map[string]string) {
		t.Helper()
		if !maps.Equal(got, want) {
			g, _ := json.MarshalIndent(got, "", " ")
			w, _ := json.MarshalIndent(want, "", " ")
			t.Errorf("%s:\n%s\nwant\n%s", when, g, w)
		}
	}

	targetSources["board"](t, root, p.old)
	if _, err := Sync(context.Background(), root, ForgeGitea); err != nil {
		t.Fatal(err)
	}
	st, err := Update(root, func(st *State) error {
		st.ReviewRequests = []ReviewRequest{{Forge: "gitea", PR: 5, SHA: mergedHead, Agent: "codex", Launch: "printed", At: time.Now()}}
		for i := range st.Cards {
			if st.Cards[i].ID == "GT-PR-8" {
				st.Cards[i].Review = &review.RecordComment{SHA: openHead, Verdict: "APPROVE", Agent: "codex", Model: "m", Effort: "high"}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// The statuses are sent to the new repository in both reads, so only the cards differ.
	st.Forge = p.new
	check("before the switch", read(st), map[string]string{
		"pickup's worktree lines":  "ahead=1, merged via #5) ahead=1, open PR #8); review record at " + openHead + ", APPROVE, codex (m, high)",
		"pickup's review requests": "none",
		"worktree sessions":        "open PR #8, gate head " + openHead,
		"handoff staleness":        "PR #5 is closed/merged",
		"handoff label":            "PR #8",
		"commit statuses":          "review record posted",
		"board":                    "GT-PR-8 GT-7 GT-PR-6 GT-PR-5",
	})

	targetSources["board"](t, root, p.new)
	p.newFails.Store(true)
	if st, err = RefreshWithBestEffortSync(context.Background(), root, 30*time.Second); err != nil || st.BoardSyncError == "" {
		t.Fatalf("refresh: %v, sync error %q; want a failed sync", err, st.BoardSyncError)
	}
	p.newFails.Store(false)
	check("after the switch", read(st), map[string]string{
		"pickup's worktree lines":  "ahead=1, no PR) ahead=1, no PR)",
		"pickup's review requests": "1", // not shown as answered by the old repository's merged #5
		"worktree sessions":        "no PR, gate head ",
		"handoff staleness":        "",
		"handoff label":            "",
		"commit statuses":          "no review record",
		"board":                    "",
	})
}
