package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"testing"
)

// spec: openspec/specs/harness/spec.md#Requirement: Read-only session facts per worktree on the board
func TestStateCarriesWorktreeSessions(t *testing.T) {
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	repo := t.TempDir()
	linked := filepath.Join(t.TempDir(), "wt")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"commit", "-q", "--allow-empty", "-m", "init"},
		{"worktree", "add", "-q", "-b", "claude/x", linked},
	} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	srv, err := NewServer(repo)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/state", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/state = %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		State      *json.RawMessage `json:"state"`
		ActiveRepo string           `json:"active_repo"`
		Sessions   []struct {
			Path   string `json:"path"`
			Branch string `json:"branch"`
			Lease  struct {
				State string `json:"state"`
			} `json:"lease"`
			Prune struct {
				Owner    string `json:"owner"`
				Reason   string `json:"reason"`
				Checkout string `json:"checkout"`
				Command  string `json:"command"`
			} `json:"prune"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.State == nil || payload.ActiveRepo == "" {
		t.Fatalf("existing fields missing: state %v, active_repo %q", payload.State != nil, payload.ActiveRepo)
	}
	if len(payload.Sessions) != 2 {
		t.Fatalf("sessions = %+v, want the main tree and the linked worktree", payload.Sessions)
	}
	s := payload.Sessions[1]
	if s.Branch != "claude/x" || s.Lease.State != "none" || s.Prune.Owner != "claude" ||
		s.Prune.Reason != "no commits yet" || s.Prune.Checkout != payload.ActiveRepo ||
		s.Prune.Command != "ateam state prune --agent claude --dry-run" {
		t.Fatalf("linked worktree session = %+v", s)
	}
}
