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
	"sync"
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

// A card made on the board is this checkout's own, whatever its ID looks like. Only a card that names no forge is placed
// by its ID (#814, review round 4).
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestLocalCardsSurviveASwitch(t *testing.T) {
	ctx := context.Background()
	for _, provider := range []ForgeProvider{ForgeGitHub, ForgeGitea} {
		target := func(repo string) ForgeConfig {
			base := map[ForgeProvider]string{ForgeGitHub: "https://api.github.com", ForgeGitea: "https://gitea.example.test"}[provider]
			return ForgeConfig{Provider: provider, BaseURL: base, Owner: "o", Repo: repo}
		}
		for writer, read := range map[string]func(root string) error{
			"refresh": func(root string) error { _, err := Refresh(ctx, root, false); return err },
			"published read": func(root string) error {
				_, err := Update(root, func(st *State) error { return st.PublishForgeRead(target("new"), false, nil, nil, nil) })
				return err
			},
		} {
			t.Run(string(provider)+"/"+writer, func(t *testing.T) {
				startGiteaPair(t, "", "old", "", "new") // clears the forge environment
				root, prefix := t.TempDir(), map[ForgeProvider]string{ForgeGitHub: "GH-", ForgeGitea: "GT-"}[provider]
				if _, err := Update(root, func(st *State) error {
					if err := st.UpsertForge(target("old")); err != nil {
						return err
					}
					if err := st.PublishForgeRead(target("old"), false, []BoardCard{{ID: prefix + "1", Title: "remote", Forge: string(provider)}}, nil, nil); err != nil {
						return err
					}
					for _, id := range []string{"GH-personal", "GT-personal", "GH-PR-2", "GT-PR-2"} {
						if _, err := st.UpsertCard(BoardCard{ID: id, Title: "local note"}); err != nil {
							return err
						}
					}
					st.Cards = append(st.Cards, BoardCard{ID: prefix + "3", Title: "names no forge"})
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				if _, err := Update(root, func(st *State) error { return st.UpsertForge(target("new")) }); err != nil {
					t.Fatal(err)
				}
				if err := read(root); err != nil {
					t.Fatal(err)
				}
				st, err := Load(root)
				if err != nil {
					t.Fatal(err)
				}
				var ids []string
				for _, c := range st.Cards {
					ids = append(ids, c.ID)
				}
				if got, want := strings.Join(ids, " "), "GH-personal GT-personal GH-PR-2 GT-PR-2"; got != want {
					t.Errorf("cards after the switch = %s, want %s", got, want)
				}
				if st.hasCardsForProvider(ForgeGitHub) || st.hasCardsForProvider(ForgeGitea) {
					t.Error("a local card counts as one a forge supplied")
				}
			})
		}
	}
}

// A linked worktree's newer cache replaces and supplies that forge's cards only, never a local one with such an ID.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestLinkedCacheLeavesLocalCards(t *testing.T) {
	gitea := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://gitea.example.test", Owner: "o", Repo: "r"}
	now, work := time.Now().UTC(), t.TempDir()
	card := func(id, forge string) BoardCard {
		return BoardCard{ID: id, Type: "pr", Column: "in-review", Branch: "claude/x", Forge: forge}
	}
	cache := func(at time.Time, cards ...BoardCard) *State {
		return &State{Forge: gitea, Cards: cards, ForgeSyncedAt: map[ForgeProvider]time.Time{ForgeGitea: at},
			ForgeSyncTarget: map[ForgeProvider]string{ForgeGitea: forgeTargetKey(gitea)}}
	}
	if err := Save(work, cache(now, card("GT-PR-3", "gitea"), card("GT-PR-4", "local"), card("GT-PR-5", ""))); err != nil {
		t.Fatal(err)
	}
	st := cache(now.Add(-time.Hour), card("GT-PR-1", "local"), card("GT-PR-2", "gitea"), card("GT-PR-6", ""))
	cards, _ := st.branchPRCardsForWorktree(Worktree{Path: work, Branch: "claude/x"})
	var ids []string
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	if got, want := strings.Join(ids, " "), "GT-PR-1 GT-PR-3 GT-PR-5"; got != want {
		t.Errorf("cards for the worktree = %s, want %s", got, want)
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

// The board can replace or remove the forge while a command is still reading it. Whether that read then arrives or
// fails, the command goes on with the edited target, so it must not go on with the previous one's cards, nor with what
// was derived from them (#814).
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestForgeEditedDuringABestEffortSync(t *testing.T) {
	edits := map[string]func(t *testing.T, root string, p *giteaPair){
		"replaced": func(t *testing.T, root string, p *giteaPair) { targetSources["board"](t, root, p.new) },
		"removed": func(t *testing.T, root string, _ *giteaPair) {
			if _, err := Update(root, func(st *State) error { st.RemoveForge(ForgeGitea); return nil }); err != nil {
				t.Error(err)
			}
		},
	}
	for edit, apply := range edits {
		for _, fails := range []bool{false, true} {
			name := edit + "/read arrives"
			if fails {
				name = edit + "/read fails"
			}
			t.Run(name, func(t *testing.T) {
				ctx := context.Background()
				p := startGiteaPair(t, "", "old", "", "new")
				root, work, _ := finishedCheckouts(t, p)
				targetSources["board"](t, root, p.old)
				if got, _ := pruneAfterSync(t, root, true); !strings.HasPrefix(got, pruneRemoves) {
					t.Fatalf("before the edit prune prints %q, want %q", got, pruneRemoves)
				}
				head := runGit(t, work, "rev-parse", "HEAD")
				before, err := Update(root, func(st *State) error {
					st.ForgeSyncedAt[ForgeGitea] = time.Now().Add(-time.Hour)
					st.Handoffs = map[string]*Handoff{"claude@claude/x": {Goal: "Review PR #5", Agent: "claude", Branch: "claude/x", CheckpointSHA: head}}
					st.refreshHandoffStaleness(false, false)
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				if h := before.Handoffs["claude@claude/x"]; !strings.Contains(h.StaleReason, "PR #5") {
					t.Fatalf("before the edit the handoff reads %q, want stale by the old repository's PR #5", h.StaleReason)
				}
				change := sync.OnceFunc(func() { apply(t, root, p) })
				if fails {
					p.oldFailure.Store(&change)
				} else {
					p.onOldMilestones.Store(&change)
				}
				st, err := RefreshWithBestEffortSync(ctx, root, 30*time.Second)
				if err != nil || st.BoardSyncError == "" {
					t.Fatalf("refresh: %v, sync error %q; want the old read dropped or failed", err, st.BoardSyncError)
				}
				saved, err := Load(root)
				if err != nil {
					t.Fatal(err)
				}
				for where, got := range map[string]*State{"returned": st, "saved": saved} {
					if got.Forge == p.old || len(got.Cards) != 0 || len(got.ForgeMilestones) != 0 {
						t.Errorf("%s state: forge %+v, %d cards, milestones %v; want the edited target with nothing of the old one", where, got.Forge, len(got.Cards), got.ForgeMilestones)
					}
					if h := got.Handoffs["claude@claude/x"]; h == nil || strings.Contains(h.StaleReason, "PR #5") {
						t.Errorf("%s handoff = %+v, want it kept and not stale by PR #5", where, h)
					}
					for _, wt := range got.Git.Worktrees {
						if wt.Branch == "claude/x" && wt.MergedIntoMain {
							t.Errorf("%s state still calls claude/x merged into main", where)
						}
					}
				}
				var out bytes.Buffer
				Prune(ctx, root, st, "claude", true, false, nil, &out)
				if warning, rest, _ := strings.Cut(out.String(), "\n"); rest != pruneKeeps || !strings.Contains(warning, "synced=never") {
					t.Errorf("prune prints %q, want %q after a warning that says synced=never", out.String(), pruneKeeps)
				}
			})
		}
	}
}

// A linked worktree's cache counts for a provider only when this checkout names a repository for that provider and the
// linked cache was read from it. A cache that names no repository is judged by the settings saved in it.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestLinkedCacheNeedsAConfiguredProvider(t *testing.T) {
	github := ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com", Owner: "o", Repo: "r"}
	gitea := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://gitea.example.test", Owner: "o", Repo: "r"}
	other := func(c ForgeConfig) ForgeConfig { c.Repo = "other"; return c }
	both := []ForgeConfig{github, gitea}
	for _, tc := range []struct {
		name         string
		ours, linked []ForgeConfig
		p            ForgeProvider
		label        string
		counts       bool
	}{
		{"github absent, one-off read", []ForgeConfig{gitea}, nil, ForgeGitHub, "github|https://api.github.com||", false},
		{"gitea absent, one-off read", []ForgeConfig{github}, nil, ForgeGitea, "gitea|||", false},
		{"github absent, named read", []ForgeConfig{gitea}, []ForgeConfig{github}, ForgeGitHub, forgeTargetKey(github), false},
		{"github named, one-off read", both, nil, ForgeGitHub, "github|https://api.github.com||", false},
		{"github matches", both, both, ForgeGitHub, forgeTargetKey(github), true},
		{"gitea matches", both, both, ForgeGitea, forgeTargetKey(gitea), true},
		{"gitea differs", both, both, ForgeGitea, forgeTargetKey(other(gitea)), false},
		{"unlabelled active, same settings", both, both, ForgeGitHub, "", true},
		{"unlabelled secondary, same settings", both, both, ForgeGitea, "", true},
		{"unlabelled secondary, other settings", both, []ForgeConfig{github, other(gitea)}, ForgeGitea, "", false},
		{"unlabelled, provider absent on both", []ForgeConfig{gitea}, nil, ForgeGitHub, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			dir := t.TempDir()
			linked := &State{Mode: ModeOn, Forge: ForgeConfig{Provider: ForgeLocal}, Forges: tc.linked, ForgesConfigured: true, BoardSyncedAt: now,
				ForgeSyncedAt: map[ForgeProvider]time.Time{tc.p: now},
				Cards:         []BoardCard{{ID: "PR-5", Number: 5, Type: "pr", Forge: string(tc.p), Column: "done", Merged: true, Branch: "claude/x", HeadSHA: "aaaaaaa"}}}
			if len(tc.linked) > 0 {
				linked.Forge = tc.linked[0]
			}
			if tc.label != "" {
				linked.ForgeSyncTarget = map[ForgeProvider]string{tc.p: tc.label}
			}
			if err := Save(dir, linked); err != nil {
				t.Fatal(err)
			}
			st := &State{Mode: ModeOn, Forge: tc.ours[0], Forges: tc.ours, ForgesConfigured: true}
			st.Git.Branch = "main"
			want := "no PR"
			if tc.counts {
				want = "merged via #5"
			}
			if got := st.WorktreePRStatus(Worktree{Path: dir, Branch: "claude/x", Head: "aaaaaaa", AheadCount: 1}); got != want {
				t.Errorf("label = %q, want %q", got, want)
			}
		})
	}
}

// The same through the commands: the linked checkout has no origin and no settings, so its one-off sync lets gh pick the
// repository, while this checkout's committed settings name only Gitea.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestPruneIgnoresALinkedOneOffSync(t *testing.T) {
	p := startGiteaPair(t, "", "old", "", "new")
	root, work, _ := finishedCheckouts(t, p)
	bin := t.TempDir()
	merged := `[{"number":5,"title":"x","state":"MERGED","mergedAt":"2026-12-01T00:00:00Z","headRefName":"claude/x","headRefOid":"` + runGit(t, work, "rev-parse", "HEAD") + `"}]`
	script := "#!/bin/sh\ncase \"$*\" in\n*'pr list'*'--state open'*) echo '[]';;\n*'pr list'*) echo '" + merged + "';;\n*) echo '[]';;\nesac\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := Sync(context.Background(), work, ForgeGitHub); err != nil {
		t.Fatal(err)
	}
	if st, err := Load(work); err != nil || !st.hasCardsForProvider(ForgeGitHub) || st.ForgeSyncTarget[ForgeGitHub] != "github|https://api.github.com||" {
		t.Fatalf("linked cache: %v, labels %v; want the one-off GitHub read", err, st.ForgeSyncTarget)
	}
	targetSources["settings"](t, root, p.new)
	p.newFails.Store(true)
	if got, synced := pruneAfterSync(t, root, true); got != pruneKeeps || synced {
		t.Errorf("prune prints %q, synced %v; want %q after a failed sync", got, synced, pruneKeeps)
	}
}

// Forgetting a forge must not take it off the automatic sync: one that was synced before is read again under its new
// target, after a local refresh and after a failed attempt too. One that was never synced still waits for its first
// explicit sync.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestChangedSecondaryForgeIsReadAgain(t *testing.T) {
	ctx := context.Background()
	p, root := startGiteaPair(t, "", "old", "", "new"), t.TempDir()
	github := ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}
	bestEffort := func(dir string) *State {
		t.Helper()
		st, err := RefreshWithBestEffortSync(ctx, dir, 30*time.Second)
		if err != nil || st.Forge.Provider != ForgeGitHub {
			t.Fatalf("refresh: %v, active %s; want GitHub active", err, st.Forge.Provider)
		}
		return st
	}
	freshGitHub := func(dir string) {
		t.Helper()
		if _, err := Update(dir, func(st *State) error {
			if err := st.UpsertForge(github); err != nil {
				return err
			}
			return st.PublishForgeRead(st.Forge, false, nil, nil, nil)
		}); err != nil {
			t.Fatal(err)
		}
	}
	freshGitHub(root)
	targetSources["board"](t, root, p.old)
	if _, err := Sync(ctx, root, ForgeGitea); err != nil {
		t.Fatal(err)
	}
	if st := bestEffort(root); len(st.Cards) != 1 || st.Cards[0].Title != "Old issue" {
		t.Fatalf("before the switch the cards are %+v, want the old repository's issue", st.Cards)
	}

	targetSources["board"](t, root, p.new)
	if st, err := Refresh(ctx, root, false); err != nil || len(st.Cards) != 0 {
		t.Fatalf("local refresh: %v, cards %+v; want none", err, st.Cards)
	}
	p.newFails.Store(true)
	for range 2 {
		if st := bestEffort(root); st.BoardSyncError == "" || !st.SyncedAtFor(p.new).IsZero() {
			t.Errorf("failing: sync error %q, synced %v; want the failed read reported", st.BoardSyncError, st.SyncedAtFor(p.new))
		}
	}
	p.newFails.Store(false)
	if st := bestEffort(root); st.BoardSyncError != "" || st.SyncedAtFor(p.new).IsZero() || len(st.Cards) != 1 || st.Cards[0].Title != "New issue" {
		t.Errorf("recovered: sync error %q, synced %v, cards %+v; want the new repository's issue", st.BoardSyncError, st.SyncedAtFor(p.new), st.Cards)
	}

	never := t.TempDir()
	freshGitHub(never)
	targetSources["board"](t, never, p.new)
	if st := bestEffort(never); st.BoardSyncError != "" || !st.SyncedAtFor(p.new).IsZero() || len(st.Cards) != 0 {
		t.Errorf("never synced: error %q, synced %v, cards %+v; want it left alone", st.BoardSyncError, st.SyncedAtFor(p.new), st.Cards)
	}
}

// A merge known only from the previous repository's pull request must not come back as git ancestry: not when this
// checkout cannot count the commits ahead of main (no local main), and not when only a linked worktree's cache knew of
// it, so this checkout has nothing of its own to forget (#814).
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestCardMergeNeverReadsAsAncestry(t *testing.T) {
	ctx := context.Background()
	for _, localMain := range []bool{true, false} {
		for _, linkedOnly := range []bool{false, true} {
			for _, remove := range []bool{false, true} {
				for _, fails := range []bool{false, true} {
					name := strings.Join([]string{
						map[bool]string{true: "local main", false: "remote main only"}[localMain],
						map[bool]string{true: "linked cache only", false: "caller synced"}[linkedOnly],
						map[bool]string{true: "removed", false: "replaced"}[remove],
						map[bool]string{true: "read fails", false: "read arrives"}[fails]}, "/")
					t.Run(name, func(t *testing.T) {
						p := startGiteaPair(t, "", "old", "", "new")
						root, work, _ := finishedCheckouts(t, p)
						if !localMain {
							runGit(t, root, "update-ref", "refs/remotes/origin/main", "HEAD")
							runGit(t, root, "branch", "-m", "topic")
							if got := runGit(t, root, "rev-list", "--count", "origin/main..claude/x"); got != "1" {
								t.Fatalf("claude/x is %s ahead of origin/main, want 1", got)
							}
						}
						targetSources["board"](t, root, p.old)
						if linkedOnly {
							targetSources["settings"](t, work, p.old)
							if _, err := Sync(ctx, work, ForgeGitea); err != nil {
								t.Fatal(err)
							}
							p.oldPulls = nil
						} else if _, err := Sync(ctx, root, ForgeGitea); err != nil {
							t.Fatal(err)
						}
						if !linkedOnly {
							if _, err := Update(root, func(st *State) error {
								st.ForgeSyncedAt[ForgeGitea] = time.Now().Add(-time.Hour)
								return nil
							}); err != nil {
								t.Fatal(err)
							}
						}
						change := sync.OnceFunc(func() {
							st, err := Load(root)
							if err != nil {
								t.Error(err)
								return
							}
							for _, wt := range st.Git.Worktrees {
								if wt.Branch == "claude/x" && !wt.MergedIntoMain {
									t.Errorf("at the edit claude/x = %+v, want it merged by the old repository's PR", wt)
								}
							}
							if remove {
								if _, err := Update(root, func(st *State) error { st.RemoveForge(ForgeGitea); return nil }); err != nil {
									t.Error(err)
								}
								return
							}
							targetSources["board"](t, root, p.new)
						})
						if fails {
							p.oldFailure.Store(&change)
						} else {
							p.onOldMilestones.Store(&change)
						}
						st, err := RefreshWithBestEffortSync(ctx, root, 30*time.Second)
						if err != nil || st.BoardSyncError == "" {
							t.Fatalf("refresh: %v, sync error %q; want the old read dropped or failed", err, st.BoardSyncError)
						}
						saved, err := Load(root)
						if err != nil {
							t.Fatal(err)
						}
						for where, got := range map[string]*State{"returned": st, "saved": saved} {
							wt := snapshotWorktree(t, got.Git, "claude/x")
							if wt.MergedIntoMain {
								t.Errorf("%s state calls claude/x merged, want not", where)
							}
							if label := got.WorktreePRStatus(wt); label != "no PR" {
								t.Errorf("%s state labels claude/x %q, want no PR", where, label)
							}
							if removable, why := got.PruneVerdict(wt, "claude", root, false); removable {
								t.Errorf("%s state lets prune remove claude/x: %s", where, why)
							}
						}
					})
				}
			}
		}
	}
}

// The merged flag is concluded anew from git's counts and the cards that count now, whatever an older cache says. Two
// zero counts can mean that git could not count, so alone they prove nothing.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestMergedFlagIsConcludedAnew(t *testing.T) {
	const head, other, mainHead = "aaaaaaa", "bbbbbbb", "9999999"
	old := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://gitea.example.test", Owner: "o", Repo: "old"}
	card := func(column, sha string) []BoardCard {
		return []BoardCard{{ID: "GT-PR-5", Number: 5, Type: "pr", Forge: "gitea", Column: column, Merged: column == "done", Branch: "claude/x", HeadSHA: sha}}
	}
	for _, tc := range []struct {
		name   string
		wt     Worktree
		cards  []BoardCard
		merged bool
		label  string
	}{
		{"old cache: the flag, no counts", Worktree{Head: head, MergedIntoMain: true}, nil, false, "no PR"},
		{"ancestor", Worktree{Head: head, BehindCount: 1}, nil, true, "merged (ancestor of main)"},
		{"diverged from main", Worktree{Head: head, AheadCount: 2, BehindCount: 1, MergedIntoMain: true}, nil, false, "no PR"},
		{"level with main", Worktree{Head: mainHead}, nil, true, "no commits yet"},
		{"same head as the merged PR, no counts", Worktree{Head: head}, card("done", head), true, "merged via #5"},
		{"same head as the merged PR, ahead", Worktree{Head: head, AheadCount: 1}, card("done", head), true, "merged via #5"},
		{"another head, the flag, no counts", Worktree{Head: head, MergedIntoMain: true}, card("done", other), false, "ahead of merged #5"},
		{"another head, ancestor", Worktree{Head: head, BehindCount: 1}, card("done", other), true, "merged via #5"},
		{"PR without a head, ahead", Worktree{Head: head, AheadCount: 2, MergedIntoMain: true}, card("done", ""), false, "unmerged commits ahead of main"},
		{"open PR on an ancestor", Worktree{Head: head, BehindCount: 1}, card("in-review", head), false, "open PR #5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.wt.Path, tc.wt.Branch = "/r/x", "claude/x"
			st := &State{Forge: old, Forges: []ForgeConfig{old}, ForgesConfigured: true, Cards: tc.cards}
			st.Git.Branch, st.Git.Worktrees = "main", []Worktree{{Path: "/r", Branch: "main", Head: mainHead}, tc.wt}
			st.ReconcileWorktrees()
			if st.Git.Worktrees[0].MergedIntoMain {
				t.Error("the default branch reads merged into itself")
			}
			wt := st.Git.Worktrees[1]
			if label := st.WorktreePRStatus(wt); wt.MergedIntoMain != tc.merged || label != tc.label {
				t.Errorf("merged %v, label %q; want %v, %q", wt.MergedIntoMain, label, tc.merged, tc.label)
			}
		})
	}
}

// Counts belong to the two commits they were taken at. A pickup that only reads heads voids them when either moved.
//
// spec: harness / Dual-forge GitHub and Gitea state sync
func TestMovedHeadVoidsItsCounts(t *testing.T) {
	const ancestor = "merged (ancestor of main)"
	for _, tc := range []struct {
		name             string
		move             func(t *testing.T, root, work string)
		x, landed        string // labels of claude/x and claude/landed afterwards
		xCounts, lCounts bool
	}{
		{"nothing moved, short for full", func(*testing.T, string, string) {}, ancestor, ancestor, true, true},
		{"the worktree moved", func(t *testing.T, _, work string) {
			runGit(t, work, "commit", "-q", "--allow-empty", "-m", "new work")
		}, "no PR", ancestor, false, true},
		{"main moved elsewhere, then checked out at a commit already seen", func(t *testing.T, root, _ string) {
			runGit(t, root, "switch", "-q", "-c", "topic", "main")
			st, err := Refresh(context.Background(), root, false)
			if err != nil {
				t.Fatal(err)
			}
			runGit(t, root, "reset", "-q", "--hard", "claude/x~1")
			ReconcilePickup(root, st, "claude", "")
			if _, err := Update(root, func(st *State) error { // counted while main still held claude/x
				for i := range st.Git.Worktrees {
					st.Git.Worktrees[i].BehindCount = 1
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			runGit(t, root, "switch", "-q", "-C", "main")
		}, "no PR", "no PR", false, false},
		{"main moved", func(t *testing.T, root, _ string) {
			runGit(t, root, "commit", "-q", "--allow-empty", "-m", "main moves")
		}, "no PR", "no PR", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := startGiteaPair(t, "", "old", "", "new")
			root, work, _ := finishedCheckouts(t, p)
			runGit(t, root, "merge", "-q", "--ff-only", "claude/x")
			runGit(t, root, "worktree", "add", "-q", "-b", "claude/landed", filepath.Join(root, ".worktrees", "claude-landed"))
			runGit(t, root, "commit", "-q", "--allow-empty", "-m", "main moves on")
			if _, err := Refresh(context.Background(), root, false); err != nil {
				t.Fatal(err)
			}
			// The same commits, spelled in full.
			st, err := Update(root, func(st *State) error {
				for i := range st.Git.Worktrees {
					wt := &st.Git.Worktrees[i]
					wt.Head = runGit(t, wt.Path, "rev-parse", "HEAD")
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			tc.move(t, root, work)
			ReconcilePickup(root, st, "claude", "")
			saved, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			for where, got := range map[string]*State{"returned": st, "saved": saved} {
				got.ReconcileWorktrees()
				for branch, want := range map[string]struct {
					label  string
					counts bool
				}{"claude/x": {tc.x, tc.xCounts}, "claude/landed": {tc.landed, tc.lCounts}} {
					wt := snapshotWorktree(t, got.Git, branch)
					if label := got.WorktreePRStatus(wt); label != want.label || (wt.BehindCount > 0) != want.counts {
						t.Errorf("%s state: %s reads %q with behind=%d, want %q, counts kept %v", where, branch, label, wt.BehindCount, want.label, want.counts)
					}
				}
			}
		})
	}
}
