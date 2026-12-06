package web

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
func TestServerEndpoints(t *testing.T) {
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	h := srv.Handler()

	// 1. GET /api/state (loopback)
	req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/state", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/state status = %d, want 200", rec.Code)
	}

	// 2. POST /api/cards
	cardBody, _ := json.Marshal(state.BoardCard{
		ID:     "ATEAM-10",
		Title:  "Build SvelteKit Kanban view",
		Column: "backlog",
	})
	req = httptest.NewRequest(http.MethodPost, testBoardURL+"/api/cards", bytes.NewReader(cardBody))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/cards status = %d: %s", rec.Code, rec.Body.String())
	}

	// 3. POST /api/cards/move
	moveBody, _ := json.Marshal(map[string]string{
		"id":     "ATEAM-10",
		"column": "in-progress",
		"agent":  "claude",
	})
	req = httptest.NewRequest(http.MethodPost, testBoardURL+"/api/cards/move", bytes.NewReader(moveBody))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/cards/move status = %d: %s", rec.Code, rec.Body.String())
	}

	// 4. POST /api/handoff
	hoBody, _ := json.Marshal(state.Handoff{
		Goal:        "Build UI",
		Addresses:   "ATEAM-10",
		Constraints: "zero runtime deps",
		DoneWhen:    "task verify green",
		ChecksToRun: "task verify",
	})
	req = httptest.NewRequest(http.MethodPost, testBoardURL+"/api/handoff", bytes.NewReader(hoBody))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/handoff status = %d: %s", rec.Code, rec.Body.String())
	}

	// 4b. #135: a different session's handoff into the same slot is refused (409); ?force=1 replaces it.
	for _, tc := range []struct {
		query string
		want  int
	}{{"", http.StatusConflict}, {"?force=1", http.StatusOK}} {
		body, _ := json.Marshal(state.Handoff{Goal: "Other session", SessionID: "web-B"})
		req = httptest.NewRequest(http.MethodPost, testBoardURL+"/api/handoff"+tc.query, bytes.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("Content-Type", "application/json")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want || (tc.want == http.StatusConflict && !strings.Contains(rec.Body.String(), "is held by")) {
			t.Fatalf("POST /api/handoff%s status = %d, want %d: %s", tc.query, rec.Code, tc.want, rec.Body.String())
		}
	}

	// 5. POST /api/mode
	modeBody, _ := json.Marshal(map[string]string{"mode": "on"})
	req = httptest.NewRequest(http.MethodPost, testBoardURL+"/api/mode", bytes.NewReader(modeBody))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/mode status = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"mode":"on"`) {
		t.Fatalf("POST /api/mode on body = %s, want mode on", rec.Body.String())
	}

	// 6. POST /api/forges (configure Gitea forge)
	forgeBody, _ := json.Marshal(map[string]string{
		"provider": "gitea",
		"base_url": "https://gitea.c360.dev",
		"owner":    "c360",
		"repo":     "ateam",
	})
	req = httptest.NewRequest(http.MethodPost, testBoardURL+"/api/forges", bytes.NewReader(forgeBody))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/forges status = %d: %s", rec.Code, rec.Body.String())
	}

	// 7. POST /api/repos (register second repo and switch active repo)
	repo2 := t.TempDir()
	_ = os.WriteFile(filepath.Join(repo2, "AGENTS.md"), []byte("# repo2\n"), 0o644)
	repoBody, _ := json.Marshal(map[string]string{"add_path": repo2})
	req = httptest.NewRequest(http.MethodPost, testBoardURL+"/api/repos", bytes.NewReader(repoBody))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/repos status = %d: %s", rec.Code, rec.Body.String())
	}

	// 8. GET / (SPA static index)
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
func TestWebhookSignatureAndRateLimit(t *testing.T) {
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	srv.webhookSecret = "top-secret-key"
	srv.limiter = newWebhookLimiter(2, time.Minute)
	h := srv.Handler()

	payload := []byte(`{"action":"opened","pull_request":{"number":42,"title":"Add Gitea webhook handler","state":"open","draft":false,"head":{"ref":"gemini/webhooks"}}}`)
	mac := hmac.New(sha256.New, []byte(srv.webhookSecret))
	mac.Write(payload)
	sigHex := hex.EncodeToString(mac.Sum(nil))

	// 1. Valid Gitea signature -> 200 OK
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/gitea", bytes.NewReader(payload))
	req.RemoteAddr = "10.0.0.1:12345"
	req.Header.Set("X-Gitea-Signature", sigHex)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/webhooks/gitea valid sig status = %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Invalid GitHub signature -> 401 Unauthorized
	reqBad := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", bytes.NewReader(payload))
	reqBad.RemoteAddr = "10.0.0.1:12345"
	reqBad.Header.Set("X-Hub-Signature-256", "sha256=deadbeef")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("POST /api/webhooks/github bad sig status = %d, want 401", recBad.Code)
	}

	// 3. Third request from same IP within window -> 429 Too Many Requests
	reqRate := httptest.NewRequest(http.MethodPost, "/api/webhooks/gitea", bytes.NewReader(payload))
	reqRate.RemoteAddr = "10.0.0.1:12345"
	reqRate.Header.Set("X-Gitea-Signature", sigHex)
	recRate := httptest.NewRecorder()
	h.ServeHTTP(recRate, reqRate)
	if recRate.Code != http.StatusTooManyRequests {
		t.Fatalf("POST /api/webhooks/gitea rate-limited status = %d, want 429", recRate.Code)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestSecurityAndFailClosedProbes(t *testing.T) {
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	h := srv.Handler()

	// Probe 1a: Unsigned webhook when ATEAM_WEBHOOK_SECRET is unset must be rejected (401).
	unsignedPayload := []byte(`{"action":"opened","issue":{"number":7,"title":"Unsigned issue","state":"open"}}`)
	reqUnsigned := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", bytes.NewReader(unsignedPayload))
	recUnsigned := httptest.NewRecorder()
	h.ServeHTTP(recUnsigned, reqUnsigned)
	if recUnsigned.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned webhook without secret status = %d, want 401", recUnsigned.Code)
	}

	// Probe 1b: Cross-origin Origin header and text/plain Content-Type must be rejected on /api/mode.
	modeBody := []byte(`{"mode":"off"}`)
	reqPlain := httptest.NewRequest(http.MethodPost, "/api/mode", bytes.NewReader(modeBody))
	reqPlain.RemoteAddr = "127.0.0.1:12345"
	reqPlain.Host = testBoardHost
	reqPlain.Header.Set("Content-Type", "text/plain")
	recPlain := httptest.NewRecorder()
	h.ServeHTTP(recPlain, reqPlain)
	if recPlain.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("POST /api/mode with text/plain status = %d, want 415", recPlain.Code)
	}

	reqEvilOrigin := httptest.NewRequest(http.MethodPost, "/api/mode", bytes.NewReader(modeBody))
	reqEvilOrigin.RemoteAddr = "127.0.0.1:12345"
	reqEvilOrigin.Host = testBoardHost
	reqEvilOrigin.Header.Set("Content-Type", "application/json")
	reqEvilOrigin.Header.Set("Origin", "https://evil.example")
	recEvilOrigin := httptest.NewRecorder()
	h.ServeHTTP(recEvilOrigin, reqEvilOrigin)
	if recEvilOrigin.Code != http.StatusForbidden {
		t.Fatalf("POST /api/mode with evil Origin status = %d, want 403", recEvilOrigin.Code)
	}

	st, err := state.Load(dir)
	if err != nil {
		t.Fatalf("state.Load: %v", err)
	}
	if st.Mode == state.ModeOff {
		t.Fatal("cross-origin or text/plain request mutated state.Mode to off")
	}

	// Probe 6 (#460): Refresh records a Hold scan error instead of failing, so the webhook answers 200,
	// but merge_allowed must stay false while the scan is unavailable: a stray Hold line and invalid UTF-8.
	// Each probe sends a distinct body: a byte-identical resend is a replay and is answered duplicate (#474).
	srv.webhookSecret = "secret-2"
	probe := 0
	postSigned := func() map[string]any {
		t.Helper()
		probe++
		payload := []byte(fmt.Sprintf(`{"action":"opened","issue":{"number":7,"title":"Unsigned issue %d","state":"open"}}`, probe))
		mac := hmac.New(sha256.New, []byte(srv.webhookSecret))
		mac.Write(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", bytes.NewReader(payload))
		req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("signed webhook status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode webhook response: %v", err)
		}
		return body
	}
	if body := postSigned(); body["merge_allowed"] != true || body["hold_scan_error"] != "" {
		t.Fatalf("clean tree: want merge_allowed true and no scan error, got %v", body)
	}
	changeDir := filepath.Join(dir, "openspec", "changes", "broken-hold")
	_ = os.MkdirAll(changeDir, 0o755)
	for name, tasks := range map[string]string{
		"stray Hold":    "## 1. Work\n\nNote for reviewers. Hold: see #12\n\n- [x] 1.1 Task\n",
		"invalid UTF-8": "## 1. Work\n- [ ] 1.1 Task\n  - Hold: blocked \xff\xfe\n",
	} {
		if err := os.WriteFile(filepath.Join(changeDir, "tasks.md"), []byte(tasks), 0o644); err != nil {
			t.Fatal(err)
		}
		body := postSigned()
		if body["merge_allowed"] != false {
			t.Fatalf("%s: expected merge_allowed false while the Hold scan is unavailable, got %v", name, body)
		}
		if scanErr, _ := body["hold_scan_error"].(string); scanErr == "" {
			t.Fatalf("%s: expected hold_scan_error in the response, got %v", name, body)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
func TestReadAuthAndLoopbackEnforcement(t *testing.T) {
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	h := srv.Handler()

	// Astra #5: 192.0.2.1:1234 (non-loopback) must be rejected when ATEAM_API_TOKEN is unset.
	for _, path := range []string{"/api/state", "/api/openspec", "/api/shortcuts"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = "192.0.2.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s from 192.0.2.1 without token status = %d, want 401", path, rec.Code)
		}
	}

	reqMut := httptest.NewRequest(http.MethodPost, "/api/mode", bytes.NewReader([]byte(`{"mode":"off"}`)))
	reqMut.RemoteAddr = "192.0.2.1:1234"
	reqMut.Header.Set("Content-Type", "application/json")
	recMut := httptest.NewRecorder()
	h.ServeHTTP(recMut, reqMut)
	if recMut.Code != http.StatusUnauthorized {
		t.Fatalf("POST /api/mode from 192.0.2.1 without token status = %d, want 401", recMut.Code)
	}

	// Astra #1 & #2: When ATEAM_API_TOKEN is set, even loopback GET/POST require X-ATeam-Token.
	srv.apiToken = "tok-secret-99"
	reqNoTok := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	reqNoTok.RemoteAddr = "127.0.0.1:12345"
	recNoTok := httptest.NewRecorder()
	h.ServeHTTP(recNoTok, reqNoTok)
	if recNoTok.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/state without token when apiToken set status = %d, want 401", recNoTok.Code)
	}

	reqWithTok := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	reqWithTok.RemoteAddr = "203.0.113.5:9000"
	reqWithTok.Header.Set("X-ATeam-Token", "tok-secret-99")
	recWithTok := httptest.NewRecorder()
	h.ServeHTTP(recWithTok, reqWithTok)
	if recWithTok.Code != http.StatusOK {
		t.Fatalf("GET /api/state with valid X-ATeam-Token status = %d, want 200", recWithTok.Code)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
func TestModeAPIRejectsLegacyLevels(t *testing.T) {
	srv, err := NewServer(t.TempDir())
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	// The levels before #270 are rejected since #275, like any unknown mode.
	for _, mode := range []string{"full", "lite", "ultra", "banana"} {
		body, _ := json.Marshal(map[string]string{"mode": mode})
		req := httptest.NewRequest(http.MethodPost, "/api/mode", bytes.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		req.Host = testBoardHost
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST /api/mode %s status = %d, want 400: %s", mode, rec.Code, rec.Body.String())
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
func TestCardWritesReportTheirEffect(t *testing.T) {
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	h := srv.Handler()
	post := func(path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, testBoardURL+path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	card := func(id string) *state.BoardCard {
		t.Helper()
		st, err := state.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		for i := range st.Cards {
			if st.Cards[i].ID == id {
				return &st.Cards[i]
			}
		}
		return nil
	}

	if rec := post("/api/cards", `{"id":"C-1","title":"t","agent":"codex","url":"https://github.com/o/r/issues/1"}`); rec.Code != http.StatusOK {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	if rec := post("/api/cards", `{"id":"C-2","title":"x","url":"javascript:alert(1)"}`); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "http or https") {
		t.Fatalf("javascript: url: %d %s, want 400 naming the rule", rec.Code, rec.Body.String())
	}
	if card("C-2") != nil {
		t.Fatal("refused card was stored")
	}

	if rec := post("/api/cards/move", `{"id":"C-1","column":"in-progress"}`); rec.Code != http.StatusOK {
		t.Fatalf("move: %d %s", rec.Code, rec.Body.String())
	}
	if c := card("C-1"); c.Agent != "codex" {
		t.Fatalf("move without agent: agent %q, want codex kept", c.Agent)
	}
	if rec := post("/api/cards/move", `{"id":"C-1","column":"in-progress","agent":""}`); rec.Code != http.StatusOK {
		t.Fatalf("unassign: %d %s", rec.Code, rec.Body.String())
	}
	if c := card("C-1"); c.Agent != "" {
		t.Fatalf("move with agent \"\": agent %q, want cleared", c.Agent)
	}

	// Design D3: a recognized, signed delivery with a script card URL takes the existing 500 and writes nothing.
	srv.webhookSecret = "s3"
	payload := []byte(`{"action":"opened","issue":{"number":9,"title":"Bad link","state":"open","html_url":"javascript:alert(1)"}}`)
	mac := hmac.New(sha256.New, []byte(srv.webhookSecret))
	mac.Write(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", bytes.NewReader(payload))
	req.RemoteAddr = "10.0.0.1:12345"
	req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	req.Header.Set("X-GitHub-Event", "issues")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("webhook with javascript: url: %d %s, want 500", rec.Code, rec.Body.String())
	}
	st, err := state.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range st.Cards {
		if strings.Contains(c.URL, "javascript:") {
			t.Fatalf("webhook stored a script URL: %+v", c)
		}
	}
}
