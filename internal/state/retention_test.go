package state

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMergeForgeCardsKeepsReferencedDonePR replays #612's history against a reference model taken from the
// scenario: a cached done PR card the sync no longer returns survives while a worktree or handoff slot names
// its branch, a returned card replaces it, and every other absent card of the synced forge is dropped.
// Generated checks are not used: the retention predicate reads three inputs (done or open, branch referenced
// by a worktree, a handoff slot or nothing, returned or absent), and the history below reaches each
// combination and each ordering that changes the outcome (keep, replace, then drop once unreferenced).
// spec: harness / Dual-forge GitHub and Gitea state sync
// spec: harness / Prune finished worktrees the caller owns
func TestMergeForgeCardsKeepsReferencedDonePR(t *testing.T) {
	clean := false
	merged := Worktree{Path: "/r/.worktrees/claude-merged", Branch: "claude/merged", Head: "aaaaaaa", Dirty: &clean, AheadCount: 1}
	closed := Worktree{Path: "/r/.worktrees/claude-closed", Branch: "claude/closed", Head: "eeeeeee", Dirty: &clean, AheadCount: 1}
	openWT := Worktree{Path: "/r/.worktrees/claude-open", Branch: "claude/open", Head: "9999999", Dirty: &clean, AheadCount: 1}

	st := defaultState()
	st.Forge.Provider = ForgeGitHub
	st.CurrentAgent = "claude"
	st.Git.Branch, st.Git.HeadSHA = "main", "0000000"
	st.Git.Worktrees = []Worktree{{Path: "/r", Branch: "main", Head: "0000000", Dirty: &clean}, merged, closed, openWT}
	st.CurrentSessionID = "S1"
	st.SetHandoff(Handoff{Goal: "Finish the docs pass", Agent: "claude", SessionID: "S1", Branch: "claude/handed", CheckpointSHA: "7777777", UpdatedAt: time.Now().UTC()})
	st.CurrentSessionID = "S2" // a different session runs pickup

	pr := func(n int, branch, column string, isMerged bool) BoardCard {
		return BoardCard{ID: "GH-PR-" + string(rune('0'+n)), Number: n, Type: "pr", Forge: "github", Column: column, Merged: isMerged, Branch: branch}
	}
	pr5 := pr(5, "claude/merged", "done", true)
	pr5.HeadSHA = "aaaaaaa"
	pr6 := pr(6, "claude/closed", "done", false)
	pr6.HeadSHA = "eeeeeee"
	pr7 := pr(7, "claude/handed", "done", true)
	pr8 := pr(8, "claude/gone", "done", true) // no worktree, no handoff slot
	pr9 := pr(9, "claude/open", "in-review", false)
	gitea := BoardCard{ID: "GT-PR-4", Number: 4, Type: "pr", Forge: "gitea", Column: "done", Merged: true, Branch: "claude/elsewhere"}
	st.Cards = []BoardCard{gitea}

	ids := func() []string {
		var out []string
		for _, c := range st.Cards {
			out = append(out, c.ID)
		}
		slices.Sort(out)
		return out
	}
	expectIDs := func(step string, want ...string) {
		t.Helper()
		slices.Sort(want)
		if got := ids(); !slices.Equal(got, want) {
			t.Fatalf("%s: cards = %v, want %v", step, got, want)
		}
	}
	expectLabel := func(step string, wt Worktree, want string) {
		t.Helper()
		if got := st.WorktreePRStatus(wt); got != want {
			t.Fatalf("%s: %s label = %q, want %q", step, wt.Branch, got, want)
		}
	}
	expectPrune := func(step string, wt Worktree, remove bool, reason string) {
		t.Helper()
		for _, force := range []bool{false, true} {
			if got, why := st.PruneVerdict(wt, "claude", "/r/me", force); got != remove || why != reason {
				t.Fatalf("%s: PruneVerdict(%s, force=%v) = (%v, %q), want (%v, %q)", step, wt.Branch, force, got, why, remove, reason)
			}
		}
	}
	handoffReasons := func() string {
		return strings.Join(st.HandoffStaleReasonsFor("claude@claude/handed", st.Handoffs["claude@claude/handed"]), "; ")
	}

	// 1. A sync reads every PR.
	st.MergeForgeCards([]BoardCard{pr5, pr6, pr7, pr8, pr9}, ForgeGitHub)
	expectIDs("sync with cards", "GH-PR-5", "GH-PR-6", "GH-PR-7", "GH-PR-8", "GH-PR-9", "GT-PR-4")

	// 2. 50 newer items closed: the sync returns none of them. Referenced done PRs stay; the
	// unreferenced done PR and the absent open PR go; the other forge's card is untouched.
	st.MergeForgeCards(nil, ForgeGitHub)
	expectIDs("sync without cards", "GH-PR-5", "GH-PR-6", "GH-PR-7", "GT-PR-4")
	expectLabel("sync without cards", merged, "merged via #5")
	expectPrune("sync without cards", merged, true, "merged via #5")
	expectLabel("sync without cards", closed, "closed without merge (#6)")
	expectPrune("sync without cards", closed, false, "closed without merge (#6)")
	expectLabel("sync without cards", openWT, "no PR")
	if got := handoffReasons(); got != "PR #7 is closed/merged" {
		t.Fatalf("sync without cards: handoff stale reasons = %q, want %q", got, "PR #7 is closed/merged")
	}

	// 3. PR #6 reopens: the returned card replaces the retained snapshot.
	reopened := pr(6, "claude/closed", "in-review", false)
	reopened.HeadSHA = "eeeeeee"
	st.MergeForgeCards([]BoardCard{reopened}, ForgeGitHub)
	expectIDs("sync with #6 reopened", "GH-PR-5", "GH-PR-6", "GH-PR-7", "GT-PR-4")
	expectLabel("sync with #6 reopened", closed, "open PR #6")

	// 4. The worktrees and the handoff slot are gone: nothing references the branches any more.
	st.Git.Worktrees = st.Git.Worktrees[:1]
	delete(st.Handoffs, "claude@claude/handed")
	st.MergeForgeCards(nil, ForgeGitHub)
	expectIDs("sync after cleanup", "GT-PR-4")
}
