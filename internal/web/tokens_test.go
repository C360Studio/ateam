package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// spec: harness / Per-run token counts on the board
func TestTokensEndpoint(t *testing.T) {
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, wt := filepath.Join(tmp, "root"), filepath.Join(tmp, "root", ".worktrees", "claude-x")
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git(tmp, "init", "-q", "-b", "main", root)
	git(root, "commit", "-q", "--allow-empty", "-m", "init")
	git(root, "worktree", "add", "-q", "-b", "claude/x", wt)

	// One Claude Code response made in the linked worktree, in the folder Claude Code names after the root.
	claude := filepath.Join(tmp, "claude")
	t.Setenv("CLAUDE_CONFIG_DIR", claude)
	t.Setenv("CODEX_HOME", filepath.Join(tmp, "codex")) // absent: no Codex sessions
	t.Setenv("ATEAM_API_TOKEN", "")
	slug := []byte(root) // Claude Code's folder name for a session started at root
	for i, c := range slug {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			slug[i] = '-'
		}
	}
	project := filepath.Join(claude, "projects", string(slug))
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"type":"assistant","cwd":"` + wt + `","sessionId":"s","timestamp":"2026-12-09T10:00:00Z","message":{"id":"m","usage":{"input_tokens":3,"cache_creation_input_tokens":0,"cache_read_input_tokens":4,"output_tokens":5}}}` + "\n"
	if err := os.WriteFile(filepath.Join(project, "s.jsonl"), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}

	srv, err := NewServer(root)
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/tokens", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("GET /api/tokens = %d %q %s", rec.Code, rec.Header().Get("Cache-Control"), rec.Body.String())
	}
	// Decode loosely, so a count present as a key (even 0) is told apart from an absent one.
	var body struct {
		Worktrees []struct {
			Path  string           `json:"path"`
			Hosts []map[string]any `json:"hosts"`
		} `json:"worktrees"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Worktrees) != 2 || body.Worktrees[0].Path != root || body.Worktrees[1].Path != wt {
		t.Fatalf("worktrees = %+v, want root then %s", body.Worktrees, wt)
	}
	c := body.Worktrees[1].Hosts[0]
	if c["host"] != "claude" || c["status"] != "ok" || c["input_tokens"] != 3.0 || c["cache_creation_input_tokens"] != 0.0 || c["cache_read_input_tokens"] != 4.0 || c["output_tokens"] != 5.0 {
		t.Fatalf("worktree claude = %v", c)
	}
	if m := body.Worktrees[0].Hosts[0]; m["status"] != "unknown" {
		t.Fatalf("root claude = %v, want unknown: the response was made in the linked worktree", m)
	}
	if _, ok := body.Worktrees[1].Hosts[1]["input_tokens"]; ok || body.Worktrees[1].Hosts[1]["status"] != "unknown" {
		t.Fatalf("codex = %v, want unknown with no count", body.Worktrees[1].Hosts[1])
	}

	// The board's read rules apply.
	for _, tc := range []struct {
		name, method, remote string
		want                 int
	}{
		{"POST refused", http.MethodPost, "127.0.0.1:5555", http.StatusMethodNotAllowed},
		{"remote without token", http.MethodGet, "192.0.2.1:1234", http.StatusUnauthorized},
	} {
		req := httptest.NewRequest(tc.method, testBoardURL+"/api/tokens", nil)
		req.RemoteAddr = tc.remote
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%s: status = %d, want %d", tc.name, rec.Code, tc.want)
		}
	}
}
