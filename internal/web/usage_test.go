package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// spec: harness / Subscription usage readings
func TestUsageEndpoint(t *testing.T) {
	t.Setenv("PATH", t.TempDir())       // no agy: the test never runs the user's CLI
	t.Setenv("CODEX_HOME", t.TempDir()) // no Codex logs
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
