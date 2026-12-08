package state

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// spec: harness / Read-only session facts per worktree on the board
func TestWorktreeSessions(t *testing.T) {
	clearAgentSessionEnv(t)
	now := time.Now()
	here, hereNS := processPlace()
	exited := exitedPID(t)
	clean := false
	base := t.TempDir()
	dir := func(name string) string {
		p := filepath.Join(base, name)
		if err := os.MkdirAll(filepath.Join(p, ".ateam"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	writeJSON := func(path string, v any) {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lease := func(path, agent, session string, pid int, age time.Duration, host string) {
		writeJSON(WriterLeasePath(path), WriterLease{Agent: agent, SessionID: session, PID: pid, LastSeen: now.Add(-age), Host: host, PIDNamespace: hereNS})
	}

	root, live, gone, remoteFresh, remoteOld := dir("root"), dir("live"), dir("gone"), dir("remote-fresh"), dir("remote-old")
	staleWT, merged, selected, mine, theirs := dir("stale"), dir("merged"), dir("selected"), dir("mine"), dir("theirs")
	review := dir(filepath.Join(".worktrees", "claude-review-pr-6"))

	lease(live, "claude", "other", os.Getpid(), time.Minute, here)
	lease(gone, "claude", "other", exited, 3*time.Minute, here)
	lease(remoteFresh, "codex", "other", exited, time.Minute, "elsewhere.example")
	lease(remoteOld, "codex", "other", exited, 2*time.Hour, "elsewhere.example")
	lease(mine, "claude", "me", exited, 3*time.Minute, here)
	lease(theirs, "claude", "other", exited, 3*time.Minute, here)
	writeJSON(CacheFilePath(staleWT), map[string]any{"handoffs": map[string]*Handoff{
		"claude@claude/stale": {Goal: "ship it; see PR #77", Agent: "claude", Branch: "claude/stale", CheckpointSHA: "1111111", UpdatedAt: now.Add(-time.Hour)},
	}})

	st := defaultState()
	st.CurrentSessionID = "me"
	st.Git.Branch, st.Git.HeadSHA = "claude/selected", "5555555"
	st.Handoffs = map[string]*Handoff{
		"claude@claude/selected": {Goal: "selected work", Agent: "claude", Branch: "claude/selected", CheckpointSHA: "5555555", SessionID: "me", UpdatedAt: now},
	}
	st.Cards = []BoardCard{
		{ID: "GH-PR-1", Number: 1, Type: "pr", Column: "done", Merged: true, Branch: "claude/merged", HeadSHA: "aaaaaaa"},
		{ID: "GH-PR-2", Number: 2, Type: "pr", Column: "done", Merged: true, Branch: "claude/selected", HeadSHA: "5555555"},
		{ID: "GH-PR-3", Number: 3, Type: "pr", Column: "done", Merged: true, Branch: "claude/mine", HeadSHA: "bbbbbbb"},
		{ID: "GH-PR-4", Number: 4, Type: "pr", Column: "done", Merged: true, Branch: "claude/theirs", HeadSHA: "ccccccc"},
		{ID: "GH-PR-6", Number: 6, Type: "pr", Column: "done", Merged: false, Branch: "codex/x", HeadSHA: "6666666"},
	}
	st.Git.Worktrees = []Worktree{
		{Path: root, Branch: "main", Head: "0000000", Dirty: &clean},
		{Path: live, Branch: "claude/live", Head: "1010101", Dirty: &clean},
		{Path: gone, Branch: "claude/gone", Head: "2020202", Dirty: &clean},
		{Path: remoteFresh, Branch: "codex/fresh", Head: "3030303", Dirty: &clean},
		{Path: remoteOld, Branch: "codex/old", Head: "4040404", Dirty: &clean},
		{Path: staleWT, Branch: "claude/stale", Head: "2222222", Dirty: &clean},
		{Path: merged, Branch: "claude/merged", Head: "aaaaaaa", Dirty: &clean},
		{Path: selected, Branch: "claude/selected", Head: "5555555", Dirty: &clean},
		{Path: mine, Branch: "claude/mine", Head: "bbbbbbb", Dirty: &clean},
		{Path: theirs, Branch: "claude/theirs", Head: "ccccccc", Dirty: &clean},
		{Path: review, Branch: "", Head: "6666666", Dirty: &clean},
	}

	byPath := func(sessions []WorktreeSession) map[string]WorktreeSession {
		m := map[string]WorktreeSession{}
		for _, s := range sessions {
			m[s.Path] = s
		}
		return m
	}
	got := byPath(WorktreeSessions(context.Background(), st, selected))
	if len(got) != len(st.Git.Worktrees) {
		t.Fatalf("got %d sessions, want %d", len(got), len(st.Git.Worktrees))
	}

	type leaseWant struct{ state, reason, place string }
	for path, want := range map[string]leaseWant{
		root:        {"none", "", ""},
		live:        {"live", "", ""},
		gone:        {"stale", "pid exited", ""},
		remoteFresh: {"unknown", "other host", "other host"},
		remoteOld:   {"stale", "past ttl", "other host"},
	} {
		s := got[path]
		if s.Lease.State != want.state || s.Lease.Reason != want.reason || s.LeasePlace != want.place {
			t.Errorf("%s lease = (%q, %q, place %q), want (%q, %q, place %q)", filepath.Base(path), s.Lease.State, s.Lease.Reason, s.LeasePlace, want.state, want.reason, want.place)
		}
	}
	if s := got[live]; s.Lease.WriterLease == nil || s.Lease.PID != os.Getpid() || s.Lease.Agent != "claude" {
		t.Errorf("live lease fields = %+v, want agent claude pid %d", s.Lease.WriterLease, os.Getpid())
	}

	if hs := got[staleWT].Handoffs; len(hs) != 1 || hs[0].Key != "claude@claude/stale" || hs[0].Goal != "ship it; see PR #77" ||
		!reflect.DeepEqual(hs[0].StaleReasons, []string{"HEAD drifted from 1111111 -> 2222222"}) {
		t.Errorf("stale worktree handoffs = %+v", hs)
	}
	if hs := got[selected].Handoffs; len(hs) != 1 || hs[0].Key != "claude@claude/selected" || len(hs[0].StaleReasons) != 0 {
		t.Errorf("selected checkout handoffs = %+v, want its own fresh slot", hs)
	}
	if hs := got[merged].Handoffs; len(hs) != 0 {
		t.Errorf("merged worktree handoffs = %+v, want none", hs)
	}

	type pruneWant struct {
		candidate     bool
		reason, owner string
		command       string
	}
	cmd := "ateam state prune --agent claude --dry-run"
	for path, want := range map[string]pruneWant{
		root:      {false, "default branch", "", ""},
		merged:    {true, "merged via #1", "claude", cmd},
		selected:  {false, "current checkout", "claude", cmd},
		mine:      {true, "merged via #3", "claude", cmd},
		theirs:    {false, "session other holds the lease (3m ago)", "claude", cmd},
		review:    {true, "review of closed PR #6", "claude", cmd},
		remoteOld: {false, "no PR", "codex", "ateam state prune --agent codex --dry-run"},
	} {
		p := got[path].Prune
		if p.Candidate != want.candidate || p.Reason != want.reason || p.Owner != want.owner || p.Command != want.command || p.Checkout != selected {
			t.Errorf("%s prune = %+v, want %+v from checkout %s", filepath.Base(path), p, want, selected)
		}
	}
	if s := got[merged]; s.PRStatus != "merged via #1" {
		t.Errorf("merged pr_status = %q, want %q", s.PRStatus, "merged via #1")
	}

	// A detached review checkout selected on the board is kept by its path: the branch check alone skips
	// detached worktrees (#273 second ruling).
	st.Git.Branch, st.Git.HeadSHA = "", "6666666"
	detached := byPath(WorktreeSessions(context.Background(), st, review))
	if p := detached[review].Prune; p.Candidate || p.Reason != "current checkout" || p.Checkout != review {
		t.Errorf("selected detached review checkout prune = %+v, want kept as current checkout", p)
	}
	if p := detached[selected].Prune; !p.Candidate || p.Reason != "merged via #2" {
		t.Errorf("unselected claude/selected prune = %+v, want candidate merged via #2", p)
	}
}

// spec: harness / Read-only session facts per worktree on the board
func TestWorktreeSessionsUnreadableCache(t *testing.T) {
	clearAgentSessionEnv(t)
	wt := t.TempDir()
	if err := os.MkdirAll(filepath.Join(wt, ".ateam"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(CacheFilePath(wt), []byte(`{"handoffs": `), 0o644); err != nil {
		t.Fatal(err)
	}
	st := defaultState()
	st.Git.Branch = "main"
	st.Git.Worktrees = []Worktree{{Path: t.TempDir(), Branch: "main"}, {Path: wt, Branch: "claude/x"}}
	s := WorktreeSessions(context.Background(), st, st.Git.Worktrees[0].Path)[1]
	if len(s.Handoffs) != 0 || s.HandoffError == "" {
		t.Fatalf("unreadable cache: handoffs %+v, error %q; want none and an error", s.Handoffs, s.HandoffError)
	}
}
