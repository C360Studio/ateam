package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/c360studio/ateam/internal/state"
)

func postHandoff(t *testing.T, h http.Handler, query, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, testBoardURL+"/api/handoff"+query, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func savedHandoffs(t *testing.T, root string) []*state.Handoff {
	t.Helper()
	st, err := state.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	var out []*state.Handoff
	for _, ho := range st.Handoffs {
		out = append(out, ho)
	}
	return out
}

// spec: harness / Durable shared state and five-field handoff
func TestHandoffEndpointOwnsServerFields(t *testing.T) {
	// The serve process's own session must never become the handoff's (#621).
	t.Setenv("ATEAM_SESSION_ID", "serve-process")
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	// A lease held by the serve process's session: an identity-less request must not release it.
	if _, err := state.WriteWriterLease(dir, "claude", "serve-process"); err != nil {
		t.Fatal(err)
	}

	rec := postHandoff(t, h, "", `{"goal":"g1","stale":true,"stale_reason":"forged","auto_compacted":true,"branch":"foreign","checkpoint_sha":"deadbeef","updated_at":"2001-01-01T00:00:00Z","post":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/handoff = %d: %s", rec.Code, rec.Body.String())
	}
	saved := savedHandoffs(t, dir)
	if len(saved) != 1 {
		t.Fatalf("saved handoffs = %d, want 1", len(saved))
	}
	ho := saved[0]
	if ho.Goal != "g1" || ho.Stale || ho.StaleReason != "" || ho.AutoCompacted || ho.Branch == "foreign" || ho.CheckpointSHA == "deadbeef" || ho.UpdatedAt.Year() == 2001 {
		t.Fatalf("saved handoff took client-sent server fields: %+v", ho)
	}
	if ho.SessionID != "" {
		t.Fatalf("session = %q, want none: the request sent none and the serve process's must not be used", ho.SessionID)
	}
	if rec.Header().Get("X-Ateam-Warning") == "" {
		t.Fatal("an identity-less handoff carries no warning header")
	}
	var resp struct {
		Goal      string `json:"goal"`
		PRComment string `json:"pr_comment"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Goal != "g1" || resp.PRComment != "skipped (post=false)" {
		t.Fatalf("response = %s (%v), want goal g1 and pr_comment skipped (post=false)", rec.Body.String(), err)
	}
	if wl, err := state.ReadWriterLease(dir); err != nil || wl == nil || wl.SessionID != "serve-process" {
		t.Fatalf("lease after an identity-less handoff = %+v, %v; want the serve process's lease kept", wl, err)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestHandoffEndpointReleasesCallerLease(t *testing.T) {
	// The agent is sent explicitly: resolved from the host environment it could differ between handoffs and
	// put them in different slots.
	t.Setenv("ATEAM_SESSION_ID", "")
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// Another session's lease stays and is reported.
	if _, err := state.WriteWriterLease(dir, "claude", "sess-B"); err != nil {
		t.Fatal(err)
	}
	rec := postHandoff(t, h, "", `{"goal":"from A","agent":"claude","session_id":"sess-A","post":false}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"writer_lease_kept"`) {
		t.Fatalf("handoff beside another session's lease = %d %s; want 200 reporting writer_lease_kept", rec.Code, rec.Body.String())
	}
	if wl, _ := state.ReadWriterLease(dir); wl == nil || wl.SessionID != "sess-B" {
		t.Fatalf("lease = %+v, want sess-B's kept", wl)
	}

	// The caller's own lease is released.
	if _, err := state.WriteWriterLease(dir, "claude", "sess-A"); err != nil {
		t.Fatal(err)
	}
	if rec := postHandoff(t, h, "", `{"goal":"from A again","agent":"claude","session_id":"sess-A","post":false}`); rec.Code != http.StatusOK {
		t.Fatalf("second handoff = %d: %s", rec.Code, rec.Body.String())
	}
	if wl, err := state.ReadWriterLease(dir); err != nil || wl != nil {
		t.Fatalf("lease after the caller's handoff = %+v, %v; want released", wl, err)
	}
	saved := savedHandoffs(t, dir)
	if len(saved) != 1 || saved[0].SessionID != "sess-A" || saved[0].Goal != "from A again" {
		t.Fatalf("saved = %+v, want one sess-A handoff", saved)
	}

	// A different session is refused while sess-A's handoff is fresh; ?force=1 replaces it.
	if rec := postHandoff(t, h, "", `{"goal":"from C","agent":"claude","session_id":"sess-C","post":false}`); rec.Code != http.StatusConflict {
		t.Fatalf("foreign session = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	if rec := postHandoff(t, h, "?force=1", `{"goal":"from C","agent":"claude","session_id":"sess-C","post":false}`); rec.Code != http.StatusOK {
		t.Fatalf("forced = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestHandoffEndpointLocalForgeSkipsPost(t *testing.T) {
	t.Setenv("ATEAM_SESSION_ID", "")
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatal(err)
	}
	rec := postHandoff(t, srv.Handler(), "", `{"goal":"local","session_id":"sess-L"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pr_comment":"skipped (local forge)"`) {
		t.Fatalf("handoff on a local forge = %d %s; want 200 and pr_comment skipped (local forge)", rec.Code, rec.Body.String())
	}
}

// spec: harness / Board state and authenticated API access
func TestUnknownAPIPathIs404(t *testing.T) {
	srv, err := NewServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	for _, path := range []string{"/api/nope", "/api/handoffs", "/api/"} {
		req := httptest.NewRequest(http.MethodGet, testBoardURL+path, nil)
		req.RemoteAddr = "127.0.0.1:12345"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("GET %s = %d %q; want 404 JSON", path, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	// A client-side route still gets the application.
	req := httptest.NewRequest(http.MethodGet, testBoardURL+"/board/some-route", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /board/some-route = %d, want 200 index.html", rec.Code)
	}
}
