package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// clearLeaseIdentityEnv pins the caller identity sources so a developer's session env cannot decide ownership.
func clearLeaseIdentityEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"ATEAM_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDE_CODE_SESSION_ID", "CODEX_SESSION_ID", "GEMINI_SESSION_ID", "HC_TERMINAL_ID", "HERDR_ENV", "HERDR_PANE_ID"} {
		t.Setenv(k, "")
	}
	t.Setenv("ATEAM_CLIENT_PID", strconv.Itoa(os.Getpid()))
}

func writeTestLease(t *testing.T, root string, wl WriterLease) []byte {
	t.Helper()
	data, err := json.Marshal(wl)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".ateam"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(WriterLeasePath(root), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return data
}

func testHandoff(session string) Handoff {
	return Handoff{Goal: "goal " + session, Agent: "claude", SessionID: session, Branch: "main", UpdatedAt: time.Now().UTC()}
}

// spec: openspec/specs/harness/spec.md#Requirement: Handoff releases only the caller's writer lease
func TestOwnsWriterLease(t *testing.T) {
	clearLeaseIdentityEnv(t)
	now := time.Now().UTC()
	live := os.Getpid()
	foreignLive := os.Getppid()
	host, pidNS := processPlace()
	tests := []struct {
		name   string
		lease  *WriterLease
		caller string
		herdr  string // the caller's HC_TERMINAL_ID
		pane   string // the caller's HERDR_PANE_ID, with HERDR_ENV=1
		client int    // the caller's ATEAM_CLIENT_PID when set; clearLeaseIdentityEnv pins it to os.Getpid()
		want   bool
	}{
		{"same session", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now}, "A", "", "", 0, true},
		{"different session same agent", &WriterLease{Agent: "claude", SessionID: "A", PID: live, LastSeen: now}, "B", "", "", 0, false},
		{"different agent", &WriterLease{Agent: "codex", SessionID: "A", PID: live, LastSeen: now}, "B", "", "", 0, false},
		{"caller session against lease without one", &WriterLease{Agent: "claude", PID: live, LastSeen: now}, "B", "", "", 0, false},
		{"no caller session, own PID", &WriterLease{Agent: "claude", SessionID: "A", PID: live, LastSeen: now, Host: host, PIDNamespace: pidNS}, "", "", "", 0, true},
		{"no caller session, client PID", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, Host: host, PIDNamespace: pidNS}, "", "", "", foreignLive, true},
		// #470: a PID recorded on another host or in another PID namespace, or with no host, proves nothing here.
		{"no caller session, own PID, other host", &WriterLease{Agent: "claude", SessionID: "A", PID: live, LastSeen: now, Host: host + "-other", PIDNamespace: pidNS}, "", "", "", 0, false},
		{"no caller session, own PID, other pid namespace", &WriterLease{Agent: "claude", SessionID: "A", PID: live, LastSeen: now, Host: host, PIDNamespace: pidNS + "-other"}, "", "", "", 0, false},
		{"no caller session, own PID, no host recorded", &WriterLease{Agent: "claude", SessionID: "A", PID: live, LastSeen: now, PIDNamespace: pidNS}, "", "", "", 0, false},
		{"no caller session, client PID, other host", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, Host: host + "-other", PIDNamespace: pidNS}, "", "", "", foreignLive, false},
		{"no caller session, client PID, other pid namespace", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, Host: host, PIDNamespace: pidNS + "-other"}, "", "", "", foreignLive, false},
		{"no caller session, foreign live PID", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, Host: host, PIDNamespace: pidNS}, "", "", "", 0, false},
		{"no caller session, matching hc terminal", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, HcTerminalID: "t1"}, "", "t1", "", 0, true},
		{"no caller session, other hc terminal", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, HcTerminalID: "t2"}, "", "t1", "", 0, false},
		// Inside a herdr pane only the pane counts; siblings share the outer hc terminal (#558).
		{"no caller session, own herdr pane", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, HerdrPaneID: "p-A", HcTerminalID: "t2"}, "", "t2", "p-A", 0, true},
		{"no caller session, sibling pane sharing hc terminal", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, HerdrPaneID: "p-A", HcTerminalID: "t2"}, "", "t2", "p-B", 0, false},
		{"no caller session, outer terminal against a pane's lease", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, HerdrPaneID: "p-A", HcTerminalID: "t2"}, "", "t2", "", 0, false},
		{"no caller session, pane against a lease without a pane", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, HcTerminalID: "t2"}, "", "t2", "p-B", 0, false},
		{"caller session decides over a matching pane", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, HerdrPaneID: "p-A"}, "B", "", "p-A", 0, false},
		{"caller session decides over a sibling pane", &WriterLease{Agent: "claude", SessionID: "A", PID: foreignLive, LastSeen: now, HerdrPaneID: "p-A"}, "A", "", "p-B", 0, true},
		{"dead PID", &WriterLease{Agent: "claude", SessionID: "A", PID: 999999, LastSeen: now}, "A", "", "", 0, false},
		{"stale last_seen", &WriterLease{Agent: "claude", SessionID: "A", PID: live, LastSeen: now.Add(-11 * time.Minute)}, "A", "", "", 0, false},
		{"lease with no identity", &WriterLease{Agent: "claude", LastSeen: now}, "", "", "", 0, false},
		{"no lease", nil, "A", "", "", 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.herdr != "" {
				t.Setenv("HC_TERMINAL_ID", tc.herdr)
			}
			if tc.pane != "" {
				t.Setenv("HERDR_ENV", "1")
				t.Setenv("HERDR_PANE_ID", tc.pane)
			}
			if tc.client != 0 {
				t.Setenv("ATEAM_CLIENT_PID", strconv.Itoa(tc.client))
			}
			if got := ownsWriterLease(tc.lease, tc.caller); got != tc.want {
				t.Fatalf("ownsWriterLease(%+v, %q) = %v, want %v", tc.lease, tc.caller, got, tc.want)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Handoff releases only the caller's writer lease
func TestSaveHandoffReleasingLease(t *testing.T) {
	clearLeaseIdentityEnv(t)
	t.Run("own lease is released", func(t *testing.T) {
		root := t.TempDir()
		writeTestLease(t, root, WriterLease{Agent: "claude", SessionID: "A", PID: os.Getpid(), LastSeen: time.Now().UTC()})
		kept, err := SaveHandoffReleasingLease(root, testHandoff("A"), false, "A", nil)
		if err != nil || kept != nil {
			t.Fatalf("SaveHandoffReleasingLease = (%+v, %v), want (nil, nil)", kept, err)
		}
		if _, err := os.Stat(WriterLeasePath(root)); !os.IsNotExist(err) {
			t.Fatalf("writer.json still present (stat err %v)", err)
		}
		st, err := Load(root)
		if err != nil || st.Writer != nil || st.Handoffs["claude@main"] == nil {
			t.Fatalf("Load = (writer %+v, slot %+v, %v), want no writer and a saved slot", st.Writer, st.Handoffs["claude@main"], err)
		}
	})
	t.Run("foreign lease is kept", func(t *testing.T) {
		root := t.TempDir()
		want := writeTestLease(t, root, WriterLease{Agent: "codex", SessionID: "A", PID: os.Getpid(), LastSeen: time.Now().UTC()})
		kept, err := SaveHandoffReleasingLease(root, testHandoff("B"), false, "B", nil)
		if err != nil || kept == nil || kept.SessionID != "A" {
			t.Fatalf("SaveHandoffReleasingLease = (%+v, %v), want the kept lease of session A", kept, err)
		}
		if got, _ := os.ReadFile(WriterLeasePath(root)); !bytes.Equal(got, want) {
			t.Fatalf("writer.json = %s, want unchanged %s", got, want)
		}
	})
	// #470: a lease carrying the caller's PID from another host or PID namespace is not the caller's to release.
	host, pidNS := processPlace()
	for _, tc := range []struct{ name, host, pidNS string }{
		{"other-host lease with the caller's PID is kept", host + "-other", pidNS},
		{"other-namespace lease with the caller's PID is kept", host, pidNS + "-other"},
		{"no-host lease with the caller's PID is kept", "", pidNS},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			want := writeTestLease(t, root, WriterLease{Agent: "claude", SessionID: "A", PID: os.Getpid(), LastSeen: time.Now().UTC(), Host: tc.host, PIDNamespace: tc.pidNS})
			kept, err := SaveHandoffReleasingLease(root, testHandoff(""), false, "", nil)
			if err != nil || kept == nil || kept.SessionID != "A" {
				t.Fatalf("SaveHandoffReleasingLease = (%+v, %v), want session A's lease kept", kept, err)
			}
			if got, _ := os.ReadFile(WriterLeasePath(root)); !bytes.Equal(got, want) {
				t.Fatalf("writer.json = %s, want unchanged %s", got, want)
			}
			if st, err := Load(root); err != nil || st.Writer == nil || st.Writer.SessionID != "A" || st.Writer.Host != tc.host {
				t.Fatalf("cached writer = (%+v, %v), want session A's lease", st.Writer, err)
			}
		})
	}
	t.Run("this-place lease with the caller's PID is released", func(t *testing.T) {
		root := t.TempDir()
		writeTestLease(t, root, WriterLease{Agent: "claude", SessionID: "A", PID: os.Getpid(), LastSeen: time.Now().UTC(), Host: host, PIDNamespace: pidNS})
		kept, err := SaveHandoffReleasingLease(root, testHandoff(""), false, "", nil)
		if err != nil || kept != nil {
			t.Fatalf("SaveHandoffReleasingLease = (%+v, %v), want (nil, nil)", kept, err)
		}
		if _, err := os.Stat(WriterLeasePath(root)); !os.IsNotExist(err) {
			t.Fatalf("writer.json still present (stat err %v)", err)
		}
	})
	t.Run("sibling pane sharing an hc terminal keeps the lease", func(t *testing.T) {
		// #558: pane p-B must not release p-A's lease through the hc terminal t2 both inherit.
		t.Setenv("HC_TERMINAL_ID", "t2")
		t.Setenv("HERDR_ENV", "1")
		t.Setenv("HERDR_PANE_ID", "p-B")
		root := t.TempDir()
		want := writeTestLease(t, root, WriterLease{Agent: "claude", SessionID: "A", PID: os.Getppid(), LastSeen: time.Now().UTC(), HerdrPaneID: "p-A", HcTerminalID: "t2"})
		kept, err := SaveHandoffReleasingLease(root, testHandoff(""), false, "", nil)
		if err != nil || kept == nil || kept.HerdrPaneID != "p-A" {
			t.Fatalf("SaveHandoffReleasingLease = (%+v, %v), want p-A's lease kept", kept, err)
		}
		if got, _ := os.ReadFile(WriterLeasePath(root)); !bytes.Equal(got, want) {
			t.Fatalf("writer.json = %s, want unchanged %s", got, want)
		}
	})
	t.Run("own herdr pane releases its lease", func(t *testing.T) {
		t.Setenv("HC_TERMINAL_ID", "t2")
		t.Setenv("HERDR_ENV", "1")
		t.Setenv("HERDR_PANE_ID", "p-A")
		root := t.TempDir()
		writeTestLease(t, root, WriterLease{Agent: "claude", SessionID: "A", PID: os.Getppid(), LastSeen: time.Now().UTC(), HerdrPaneID: "p-A", HcTerminalID: "t2"})
		kept, err := SaveHandoffReleasingLease(root, testHandoff(""), false, "", nil)
		if err != nil || kept != nil {
			t.Fatalf("SaveHandoffReleasingLease = (%+v, %v), want (nil, nil)", kept, err)
		}
		if _, err := os.Stat(WriterLeasePath(root)); !os.IsNotExist(err) {
			t.Fatalf("writer.json still present (stat err %v)", err)
		}
	})
	t.Run("refused handoff changes neither file", func(t *testing.T) {
		root := t.TempDir()
		if _, err := SaveHandoffReleasingLease(root, testHandoff("A"), false, "A", nil); err != nil {
			t.Fatalf("seed handoff A: %v", err)
		}
		lease := writeTestLease(t, root, WriterLease{Agent: "claude", SessionID: "B", PID: os.Getpid(), LastSeen: time.Now().UTC()})
		cache, err := os.ReadFile(CacheFilePath(root))
		if err != nil {
			t.Fatal(err)
		}
		_, err = SaveHandoffReleasingLease(root, testHandoff("B"), false, "B", nil)
		var held *HandoffSlotHeldError
		if !errors.As(err, &held) {
			t.Fatalf("handoff B over A's fresh slot err = %v, want *HandoffSlotHeldError", err)
		}
		if got, _ := os.ReadFile(WriterLeasePath(root)); !bytes.Equal(got, lease) {
			t.Fatalf("refused handoff changed writer.json: %s, want %s", got, lease)
		}
		if got, _ := os.ReadFile(CacheFilePath(root)); !bytes.Equal(got, cache) {
			t.Fatalf("refused handoff changed state.json")
		}
	})
}

// spec: openspec/specs/harness/spec.md#Requirement: Handoff releases only the caller's writer lease
func TestLeaseWrittenDuringHandoffSurvives(t *testing.T) {
	clearLeaseIdentityEnv(t)
	root := t.TempDir()
	writeTestLease(t, root, WriterLease{Agent: "claude", SessionID: "A", PID: os.Getpid(), LastSeen: time.Now().UTC()})
	done := make(chan struct{})
	var writeErr error
	t.Cleanup(func() { AfterLeaseDecision, beforeFlock = nil, nil })
	AfterLeaseDecision = func() {
		// The handoff holds the lock and has judged A's lease as its own. A replacement write starts now and
		// either reaches the lock (and must wait) or finishes without it.
		blocking := make(chan struct{}, 1)
		beforeFlock = func() { blocking <- struct{}{} }
		go func() {
			defer close(done)
			_, writeErr = WriteWriterLease(root, "codex", "C")
		}()
		select {
		case <-blocking:
		case <-done:
		}
	}
	if _, err := SaveHandoffReleasingLease(root, testHandoff("A"), false, "A", nil); err != nil {
		t.Fatalf("SaveHandoffReleasingLease: %v", err)
	}
	<-done
	if writeErr != nil {
		t.Fatalf("WriteWriterLease: %v", writeErr)
	}
	wl, err := ReadWriterLease(root)
	if err != nil || wl == nil || wl.SessionID != "C" {
		t.Fatalf("lease after handoff = (%+v, %v), want session C's replacement lease", wl, err)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Handoff releases only the caller's writer lease
func TestSaveHandoffReportsFailedRelease(t *testing.T) {
	clearLeaseIdentityEnv(t)
	root := t.TempDir()
	writeTestLease(t, root, WriterLease{Agent: "claude", SessionID: "A", PID: os.Getpid(), LastSeen: time.Now().UTC()})
	t.Cleanup(func() { AfterLeaseDecision = nil })
	AfterLeaseDecision = func() { blockLeaseRemoval(t, root) }
	_, err := SaveHandoffReleasingLease(root, testHandoff("A"), false, "A", nil)
	var rel *LeaseReleaseError
	if !errors.As(err, &rel) {
		t.Fatalf("err = %v, want *LeaseReleaseError", err)
	}
	st, err := Load(root)
	if err != nil || st.Handoffs["claude@main"] == nil || st.Handoffs["claude@main"].Goal != "goal A" {
		t.Fatalf("handoff not saved: %+v (%v)", st.Handoffs, err)
	}
}

// blockLeaseRemoval replaces writer.json with a non-empty directory, which os.Remove cannot delete.
func blockLeaseRemoval(t *testing.T, root string) {
	if err := os.Remove(WriterLeasePath(root)); err != nil {
		t.Error(err)
	}
	if err := os.MkdirAll(filepath.Join(WriterLeasePath(root), "x"), 0o755); err != nil {
		t.Error(err)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Durable shared state and five-field handoff
func TestResolveSessionFromClaudeCodeEnv(t *testing.T) {
	// Claude Code exports CLAUDE_CODE_SESSION_ID to its Bash tool and no CLAUDE_SESSION_ID (#293).
	clearAgentSessionEnv(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "cc-sess")
	if got := ResolveActiveSessionID(t.TempDir(), ""); got != "cc-sess" {
		t.Fatalf("ResolveActiveSessionID = %q, want cc-sess", got)
	}
	if got := ResolveActiveSessionID(t.TempDir(), "explicit"); got != "explicit" {
		t.Fatalf("explicit session = %q, want explicit", got)
	}
	// An operator's explicit override still outranks the host's export.
	t.Setenv("CLAUDE_SESSION_ID", "override")
	if got := ResolveEnvSessionID(); got != "override" {
		t.Fatalf("ResolveEnvSessionID = %q, want override", got)
	}
}

// TestForeignPlacePIDGivesNoIdentity covers the session-start identity fallback (#470): with no explicit,
// environment or terminal identity, only a lease recorded in this host and PID namespace lends its agent and session.
//
// spec: openspec/specs/harness/spec.md#Requirement: Handoff releases only the caller's writer lease
func TestForeignPlacePIDGivesNoIdentity(t *testing.T) {
	clearLeaseIdentityEnv(t)
	for _, k := range []string{"ATEAM_AGENT", "CLAUDECODE", "ANTIGRAVITY_AGENT", "ANTIGRAVITY_CONVERSATION_ID"} {
		t.Setenv(k, "")
	}
	host, pidNS := processPlace()
	for _, tc := range []struct {
		name, host, pidNS   string
		wantAgent, wantSess string
	}{
		{"this place", host, pidNS, "codex", "A"},
		{"other host", host + "-other", pidNS, "agent", ""},
		{"other pid namespace", host, pidNS + "-other", "agent", ""},
		{"no host recorded", "", pidNS, "agent", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			lease := WriterLease{Agent: "codex", SessionID: "A", PID: os.Getpid(), LastSeen: time.Now().UTC(), Host: tc.host, PIDNamespace: tc.pidNS}
			writeTestLease(t, root, lease)
			if got := ResolveActiveAgentForSession("", "", "", "feature/x", &lease); got != tc.wantAgent {
				t.Errorf("ResolveActiveAgentForSession = %q, want %q", got, tc.wantAgent)
			}
			if got := ResolveActiveSessionID(root, ""); got != tc.wantSess {
				t.Errorf("ResolveActiveSessionID = %q, want %q", got, tc.wantSess)
			}
		})
	}
}
