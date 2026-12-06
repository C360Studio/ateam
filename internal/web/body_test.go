package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/c360studio/ateam/internal/state"
)

// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
func TestWholeBodyBoundedBeforeAnyChange(t *testing.T) {
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	srv.webhookSecret = "s3cret"
	h := srv.Handler()

	post := func(path string, body []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, testBoardURL+path, bytes.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	card := `{"id":"ATEAM-1","title":"ok","column":"backlog"}`
	const limit = 1 << 20 // 1 MiB, written out rather than read from the code under test
	cases := []struct {
		name string
		body string
		want int
	}{
		{"one byte over the limit", card + strings.Repeat(" ", limit+1-len(card)), http.StatusRequestEntityTooLarge},
		{"valid value padded far past the limit", card + strings.Repeat(" ", 2*limit), http.StatusRequestEntityTooLarge},
		{"two JSON values", card + card, http.StatusBadRequest},
	}
	for _, tc := range cases {
		rec := post("/api/cards", []byte(tc.body))
		if rec.Code != tc.want {
			t.Fatalf("%s: status = %d, want %d: %s", tc.name, rec.Code, tc.want, rec.Body.String())
		}
		st, err := state.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(st.Cards) != 0 {
			t.Fatalf("%s: a refused body wrote %d cards", tc.name, len(st.Cards))
		}
	}

	// Exactly at the limit, with trailing whitespace, is one value and is handled as before.
	if rec := post("/api/cards", []byte(card+strings.Repeat(" ", limit-len(card)))); rec.Code != http.StatusOK {
		t.Fatalf("body at the limit: status = %d: %s", rec.Code, rec.Body.String())
	}

	// A webhook over the limit is refused as too large before its signature is checked (it would otherwise be a 401).
	for _, path := range []string{"/api/webhooks/github", "/api/webhooks/gitea"} {
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(make([]byte, limit+1)))
		req.RemoteAddr = "10.0.0.9:1"
		req.Header.Set("X-Hub-Signature-256", "sha256=00")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("%s over the limit: status = %d, want 413: %s", path, rec.Code, rec.Body.String())
		}
	}
}
