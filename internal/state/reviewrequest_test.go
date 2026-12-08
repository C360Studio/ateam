package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/review"
)

// writeWorktreeCache writes a linked worktree's .ateam/state.json holding only the given requests.
func writeWorktreeCache(t *testing.T, dir string, reqs []ReviewRequest) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"review_requests": reqs})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".ateam"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(CacheFilePath(dir), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// spec: harness / Outstanding review request in pickup
func TestPickupReviewRequests(t *testing.T) {
	const head = "abc1234def5678abc1234def5678abc1234def56"
	fiveMin := time.Now().Add(-5 * time.Minute)
	coord := ReviewRequest{Forge: "github", PR: 12, SHA: head, Agent: "codex", Model: "gpt-6-astra", Effort: "medium",
		Requester: "claude/coordinator", Launch: "printed", At: fiveMin}
	// The literal line the requirement's first scenario names; 5m comes from At, abc1234 is head's first 7.
	const line = "Review requests: 1\n  - github #12 at abc1234, codex (gpt-6-astra, medium), 5m ago from claude/coordinator, launch printed\n"
	at := func(f func(*ReviewRequest)) ReviewRequest { r := coord; f(&r); return r }
	// older differs from coord in commit, reviewer and requester, so the line shows which one won.
	older := ReviewRequest{Forge: "github", PR: 12, SHA: "9876543210fedcba9876543210fedcba98765432", Agent: "gemini", Model: "gemini-4-argon", Effort: "high",
		Requester: "claude/old", Launch: "executed", At: time.Now().Add(-2 * time.Hour)}
	for _, tc := range []struct {
		name   string
		own    []ReviewRequest
		other  []ReviewRequest
		other2 []ReviewRequest // a second linked worktree, visited after other
		cards  []BoardCard
		want   string
		absent bool
	}{
		// The coordinator's checkout is the only one holding the request; PR 12 has no worktree here and no card.
		{name: "no-pr-worktree-no-card", other: []ReviewRequest{coord}, want: line},
		{name: "record-at-request-sha", other: []ReviewRequest{coord},
			cards: []BoardCard{{Type: "pr", Number: 12, Forge: "github", Column: "in-review", Review: &review.RecordComment{SHA: "abc1234"}}}, absent: true},
		{name: "record-at-older-sha", other: []ReviewRequest{coord},
			cards: []BoardCard{{Type: "pr", Number: 12, Forge: "github", Column: "in-review", Review: &review.RecordComment{SHA: "0123456"}}}, want: line},
		{name: "done-card", other: []ReviewRequest{coord}, cards: []BoardCard{{Type: "pr", Number: 12, Forge: "github", Column: "done"}}, absent: true},
		// A done card of the other forge says nothing about this PR.
		{name: "done-card-other-forge", other: []ReviewRequest{coord}, cards: []BoardCard{{Type: "pr", Number: 12, Forge: "gitea", Column: "done"}}, want: line},
		// The newest request per forge and PR wins whichever cache is visited first (PR #749 review R1): this checkout's
		// cache is visited before every linked one, and linked caches in worktree order.
		{name: "current-older-linked-newer", own: []ReviewRequest{older}, other: []ReviewRequest{coord}, want: line},
		{name: "current-newer-linked-older", own: []ReviewRequest{coord}, other: []ReviewRequest{older}, want: line},
		{name: "linked-newer-then-linked-older", other: []ReviewRequest{coord}, other2: []ReviewRequest{older}, want: line},
		{name: "linked-older-then-linked-newer", other: []ReviewRequest{older}, other2: []ReviewRequest{coord}, want: line},
		{name: "same-session", own: []ReviewRequest{at(func(r *ReviewRequest) { r.Launch = "executed"; r.ReviewerSession = "conv-7" })},
			want: "Review requests: 1\n  - github #12 at abc1234, codex (gpt-6-astra, medium), 5m ago from claude/coordinator, launch executed to session conv-7\n"},
		{name: "none", absent: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			other, other2 := t.TempDir(), t.TempDir()
			writeWorktreeCache(t, other, tc.other)
			writeWorktreeCache(t, other2, tc.other2)
			st := &State{ReviewRequests: tc.own, Cards: tc.cards, Git: GitStatus{Branch: "main", Worktrees: []Worktree{
				{Path: t.TempDir(), Branch: "main", Head: "1111111"},
				{Path: other, Branch: "claude/coordinator", Head: "2222222"},
				{Path: other2, Branch: "claude/old", Head: "3333333"},
			}}}
			var b strings.Builder
			writePickupWorktrees(&b, st)
			got := b.String()
			if tc.absent {
				if strings.Contains(got, "Review requests") {
					t.Fatalf("pickup lists a request:\n%s", got)
				}
				return
			}
			if !strings.HasSuffix(got, tc.want) {
				t.Fatalf("pickup =\n%s\nwant it to end with\n%s", got, tc.want)
			}
		})
	}
}

// spec: harness / Outstanding review request in pickup
func TestRecordReviewRequest(t *testing.T) {
	st := &State{
		Cards: []BoardCard{{Type: "pr", Number: 7, Forge: "github", Column: "done"}},
		ReviewRequests: []ReviewRequest{
			{Forge: "github", PR: 12, SHA: "aaaaaaa"},
			{Forge: "gitea", PR: 12, SHA: "bbbbbbb"},
			{Forge: "github", PR: 7, SHA: "ccccccc"},
			{Forge: "github", PR: 9, SHA: "ddddddd"},
		},
	}
	st.RecordReviewRequest(ReviewRequest{Forge: "github", PR: 12, SHA: "eeeeeee"})
	var got []string
	for _, r := range st.ReviewRequests {
		got = append(got, r.Forge+"#"+r.SHA)
	}
	// github #12 replaced, gitea #12 kept, done #7 dropped, #9 (no card) kept, new entry last.
	want := "gitea#bbbbbbb github#ddddddd github#eeeeeee"
	if strings.Join(got, " ") != want {
		t.Fatalf("requests = %v, want %s", got, want)
	}
}
