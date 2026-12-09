package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// spec: harness / Subscription usage readings
func TestUsageEndpoint(t *testing.T) {
	t.Setenv("PATH", t.TempDir())       // no agy: the test never runs the user's CLI
	t.Setenv("CODEX_HOME", t.TempDir()) // no Codex logs
	home := t.TempDir()                 // no Claude Code status line cache
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("ATEAM_API_TOKEN", "")
	srv, err := NewServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/usage", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/usage = %d %s", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("Cache-Control = %q", cc)
	}
	// Decode loosely, so a figure present on an unknown host (even 0) is seen as a key, not a zero value.
	var body struct {
		Hosts []map[string]any `json:"hosts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := []string{"claude", "codex", "antigravity", "gemini"}
	if len(body.Hosts) != len(want) {
		t.Fatalf("hosts = %v", body.Hosts)
	}
	for i, host := range body.Hosts {
		if host["host"] != want[i] || host["status"] != "unknown" || host["reason"] == "" {
			t.Fatalf("host %d = %v, want %s unknown with a reason", i, host, want[i])
		}
		for _, k := range []string{"read_at", "windows", "plan_type"} {
			if _, ok := host[k]; ok {
				t.Fatalf("unknown host %s carries %q: %v", want[i], k, host)
			}
		}
	}

	// The board's read rules apply: GET only, loopback without a token, the token when configured.
	cases := []struct {
		name, method, remote, token string
		configured                  string
		want                        int
	}{
		{"POST refused", http.MethodPost, "127.0.0.1:5555", "", "", http.StatusMethodNotAllowed},
		{"remote without token", http.MethodGet, "192.0.2.1:1234", "", "", http.StatusUnauthorized},
		{"token configured, not sent", http.MethodGet, "127.0.0.1:5555", "", "tok-usage", http.StatusUnauthorized},
		{"token configured and sent", http.MethodGet, "127.0.0.1:5555", "tok-usage", "tok-usage", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv.apiToken = tc.configured
			req := httptest.NewRequest(tc.method, testBoardURL+"/api/usage", nil)
			req.RemoteAddr = tc.remote
			if tc.token != "" {
				req.Header.Set("X-ATeam-Token", tc.token)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

// spec: harness / Subscription usage readings
func TestUsageEndpointWithUnreportableSourceTime(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	t.Setenv("ATEAM_API_TOKEN", "")
	// The reviewer's R1 input: a Codex event at a +24:00 zone, which Go parses but cannot write as JSON. Before the
	// fix the whole response was an empty 200 body; now only Codex is unknown and every host is returned.
	dir := filepath.Join(home, "sessions", "2026", "12", "08")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"timestamp":"2026-12-08T22:01:35+24:00","type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":5,"window_minutes":300,"resets_at":1}}}}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "rollout-r.jsonl"), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	srv, err := NewServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/usage", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	var body struct {
		Hosts []map[string]any `json:"hosts"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || len(body.Hosts) != 4 {
		t.Fatalf("status %d body %q, want 200 with four hosts", rec.Code, rec.Body.String())
	}
	codex := body.Hosts[1]
	if codex["host"] != "codex" || codex["status"] != "unknown" || !strings.Contains(codex["reason"].(string), "cannot be reported") {
		t.Fatalf("codex = %v, want unknown naming the unreportable time", codex)
	}
	if _, ok := codex["windows"]; ok {
		t.Fatalf("unknown codex carries windows: %v", codex)
	}
}

// An invalid status line log line (here a reset time no JSON encoder accepts) is skipped, leaving /api/usage a valid
// JSON body with claude unknown, rather than a 200 with a broken body (review R2 on PR #753).
//
// spec: harness / Subscription usage readings
func TestUsageEndpointSurvivesInvalidClaudeLog(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("CODEX_HOME", t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("ATEAM_API_TOKEN", "")
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(cacheDir, "ateam", "claude-statusline-"+time.Now().UTC().Format(time.DateOnly)+".jsonl")
	if err := os.MkdirAll(filepath.Dir(cache), 0o700); err != nil {
		t.Fatal(err)
	}
	bad := `{"rate_limits":{"five_hour":{"used_percentage":5,"resets_at":999999999999}},"seen_at":"2026-12-09T10:00:00Z"}` + "\n"
	if err := os.WriteFile(cache, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	srv, err := NewServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/usage", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	var body struct {
		Hosts []map[string]any `json:"hosts"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || len(body.Hosts) != 4 {
		t.Fatalf("GET /api/usage = %d %q", rec.Code, rec.Body.String())
	}
	if h := body.Hosts[0]; h["host"] != "claude" || h["status"] != "unknown" {
		t.Fatalf("claude = %v, want unknown", h)
	}
}
