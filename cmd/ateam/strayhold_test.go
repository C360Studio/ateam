package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c360studio/ateam/internal/state"
)

// spec: openspec/specs/harness/spec.md#Requirement: Lifecycle hook normalization under 10ms
// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestStateHandoffAndPickupSurviveStrayHold(t *testing.T) {
	// #460: a Hold: line outside every task block made Refresh fail, so handoff exited 1 and wrote nothing.
	dir := t.TempDir()
	cached := []state.HoldItem{{File: "openspec/changes/old/tasks.md", Line: 3, Text: "Hold: cached"}}
	if err := state.Save(dir, &state.State{Mode: state.ModeOn, Holds: cached}); err != nil {
		t.Fatal(err)
	}
	changeDir := filepath.Join(dir, "openspec", "changes", "stray")
	if err := os.MkdirAll(changeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(changeDir, "tasks.md"), []byte("## 1. Work\n\nNote for reviewers. Hold: see #12\n\n- [x] 1.1 Task\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stderr := captureStderr(t, func() int {
		return runStateHandoff(dir, []string{"--agent", "claude", "--session", "S", "--goal", "goal 460", "--no-post"})
	})
	if code != 0 {
		t.Fatalf("handoff with a stray Hold = %d, stderr %q; want 0", code, stderr)
	}
	st, err := state.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.LastHandoff == nil || st.LastHandoff.Goal != "goal 460" {
		t.Fatalf("handoff not written: %+v", st.LastHandoff)
	}
	if !strings.Contains(st.HoldScanError, "openspec/changes/stray/tasks.md:3: Hold: outside task block") {
		t.Fatalf("HoldScanError = %q, want the stray line named", st.HoldScanError)
	}
	// A change whose tasks.md cannot be read stops the queue scan too, and both errors are kept.
	if err := os.MkdirAll(filepath.Join(dir, "openspec", "changes", "unreadable", "tasks.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	if st, err = state.Refresh(t.Context(), dir, false); err != nil || !strings.Contains(st.HoldScanError, "queue unavailable: cannot read openspec/changes/unreadable/tasks.md") {
		t.Fatalf("refresh: %v, HoldScanError %q; want the queue error recorded", err, st.HoldScanError)
	}
	if len(st.Holds) != 1 || st.Holds[0].Text != "Hold: cached" {
		t.Fatalf("expected the cached holds kept, got %+v", st.Holds)
	}

	code, stdout := captureStdout(t, func() int {
		return runStatePickup(dir, []string{"--agent", "claude", "--session", "S"})
	})
	if code != 0 {
		t.Fatalf("pickup with a stray Hold = %d, want 0", code)
	}
	if !strings.Contains(stdout, "holds=unavailable") || !strings.Contains(stdout, "WARNING: Hold/OpenSpec scan failed") {
		t.Fatalf("pickup must disclose the unavailable scan, got:\n%s", stdout)
	}

	// Only the validators stay fail-closed.
	if code, _ := captureStderr(t, func() int { return runStateHolds(dir) }); code != 1 {
		t.Fatalf("state holds with a stray Hold = %d, want 1", code)
	}
}
