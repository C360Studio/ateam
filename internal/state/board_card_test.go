package state

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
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
