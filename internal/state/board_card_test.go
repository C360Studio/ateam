package state

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
func TestMoveCardAgentOmittedKeepsEmptyClears(t *testing.T) {
	st := &State{Cards: []BoardCard{{ID: "C-1", Title: "t", Column: "backlog", Agent: "codex"}}}
	if _, err := st.MoveCard("C-1", "in-progress", nil); err != nil {
		t.Fatal(err)
	}
	if st.Cards[0].Agent != "codex" || st.Cards[0].Column != "in-progress" {
		t.Fatalf("omitted agent: got agent %q column %q, want codex in-progress", st.Cards[0].Agent, st.Cards[0].Column)
	}
	gemini := " gemini "
	if _, err := st.MoveCard("C-1", "in-progress", &gemini); err != nil {
		t.Fatal(err)
	}
	if st.Cards[0].Agent != "gemini" {
		t.Fatalf("set agent: got %q, want gemini", st.Cards[0].Agent)
	}
	empty := ""
	got, err := st.MoveCard("C-1", "in-review", &empty)
	if err != nil {
		t.Fatal(err)
	}
	if st.Cards[0].Agent != "" || got.Agent != "" {
		t.Fatalf("empty agent: stored %q returned %q, want both cleared", st.Cards[0].Agent, got.Agent)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
func TestUpsertCardURLScheme(t *testing.T) {
	for _, tc := range []struct {
		url string
		ok  bool
	}{
		{"", true},
		{"https://github.com/o/r/pull/1", true},
		{"http://gitea.local:3000/o/r/issues/2", true},
		{"javascript:alert(1)", false},
		{"JavaScript:alert(1)", false},
		{"data:text/html,<b>x</b>", false},
		{"//evil.example/x", false},
		{"github.com/o/r/pull/1", false},
		{"https://", false},
		{"http://", false},
		{"ftp://host/x", false},
	} {
		st := &State{}
		_, err := st.UpsertCard(BoardCard{Title: "t", URL: tc.url})
		if tc.ok && err != nil {
			t.Errorf("UpsertCard(url %q) = %v, want accepted", tc.url, err)
		}
		if !tc.ok && (err == nil || len(st.Cards) != 0) {
			t.Errorf("UpsertCard(url %q) err=%v cards=%d, want refused with nothing stored", tc.url, err, len(st.Cards))
		}
	}
	// A refused upsert leaves an existing card untouched.
	st := &State{Cards: []BoardCard{{ID: "C-1", Title: "old", URL: "https://x.example/1"}}}
	if _, err := st.UpsertCard(BoardCard{ID: "C-1", Title: "new", URL: "javascript:alert(1)"}); err == nil {
		t.Fatal("bad URL accepted on replace")
	}
	if st.Cards[0].Title != "old" || st.Cards[0].URL != "https://x.example/1" {
		t.Fatalf("refused replace changed the card: %+v", st.Cards[0])
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
func TestBoardSyncedAtOmittedUntilSynced(t *testing.T) {
	b, err := json.Marshal(&State{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "board_synced_at") {
		t.Fatalf("unsynced state JSON carries board_synced_at: %s", b)
	}
	b, err = json.Marshal(&State{BoardSyncedAt: time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"board_synced_at":"2026-12-06T00:00:00Z"`) {
		t.Fatalf("synced state JSON lacks board_synced_at: %s", b)
	}
}
