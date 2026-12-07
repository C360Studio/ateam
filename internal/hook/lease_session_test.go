package hook

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c360studio/ateam/internal/state"
)

// spec: harness / Lifecycle hook normalization under 10ms
func TestTurnHooksWriteNoLeaseWithoutSession(t *testing.T) {
	for _, k := range []string{"ATEAM_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDE_CODE_SESSION_ID", "CODEX_SESSION_ID", "GEMINI_SESSION_ID", "ANTIGRAVITY_CONVERSATION_ID", "ATEAM_ROLE"} {
		t.Setenv(k, "")
	}
	dir := t.TempDir()
	headsDir := filepath.Join(dir, ".git", "refs", "heads")
	if err := os.MkdirAll(headsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/topic\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(headsDir, "topic"), []byte("990e19c000000000000000000000000000000000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, ev := range []string{"before-prompt", "turn-end"} {
		if _, err := Handle(dir, ev, strings.NewReader(`{"prompt":"go"}`)); err != nil {
			t.Fatalf("%s: %v", ev, err)
		}
		if _, err := os.Stat(state.WriterLeasePath(dir)); !os.IsNotExist(err) {
			t.Fatalf("%s with no session wrote a lease (stat err %v)", ev, err)
		}
		// With a session the same event takes the lease, so the fixture reaches the write.
		if _, err := Handle(dir, ev, strings.NewReader(`{"prompt":"go","session_id":"s1"}`)); err != nil {
			t.Fatalf("%s: %v", ev, err)
		}
		wl, err := state.ReadWriterLease(dir)
		if err != nil || wl == nil || wl.SessionID != "s1" {
			t.Fatalf("%s with session s1: lease %+v, %v; want s1", ev, wl, err)
		}
		if err := os.Remove(state.WriterLeasePath(dir)); err != nil {
			t.Fatal(err)
		}
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestSessionStartShowsNestedState(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	api := filepath.Join(root, "services", "api")
	if err := os.MkdirAll(filepath.Join(api, ".ateam"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state.CacheFilePath(api), []byte(`{"handoffs":{"claude@feat":{"goal":"nested goal","agent":"claude","branch":"feat"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(api)
	out, err := Probe(root, "session-start")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(out)
	if !strings.Contains(string(data), "Nested state (no longer read since #621)") || !strings.Contains(string(data), "nested goal (claude@feat, ") {
		t.Fatalf("session-start from services/api lacks the nested-state notice: %s", data)
	}
}
