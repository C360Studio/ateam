package web

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/c360studio/ateam/internal/review"
	"github.com/c360studio/ateam/internal/state"
)

func cardByID(t *testing.T, dir, id string) (state.BoardCard, bool) {
	t.Helper()
	st, err := state.Load(dir)
	if err != nil {
		t.Fatalf("state.Load: %v", err)
	}
	for _, c := range st.Cards {
		if c.ID == id {
			return c, true
		}
	}
	return state.BoardCard{}, false
}

// postWebhook posts payload to forge's webhook route with the given event headers, signed when secret is set.
func postWebhook(t *testing.T, h http.Handler, forge, secret string, headers map[string]string, payload string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/"+forge, bytes.NewReader([]byte(payload)))
	req.RemoteAddr = "127.0.0.1:40000"
	req.Host = testBoardHost
	if secret != "" {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(payload))
		sig := hex.EncodeToString(mac.Sum(nil))
		if forge == "gitea" {
			req.Header.Set("X-Gitea-Signature", sig)
		} else {
			req.Header.Set("X-Hub-Signature-256", "sha256="+sig)
		}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec.Code, body
}

// A webhook updates only the fields it carries on a synced card, and only issue and pull request events with a
// board meaning write at all (#609).
//
// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
func TestWebhookEventsAndCardPatch(t *testing.T) {
	t.Setenv("ATEAM_WEBHOOK_SECRET", "")
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	const secret = "hook-secret"
	srv.webhookSecret = secret
	h := srv.Handler()

	rec := &review.RecordComment{SHA: "abc1234", Verdict: "APPROVE", Agent: "codex", Model: "gpt-6-astra", Effort: "medium"}
	rejections := []state.ReviewRound{{RecordComment: review.RecordComment{SHA: "0001111", Verdict: "REQUEST CHANGES"}}}
	if _, err := state.Update(dir, func(st *state.State) error {
		st.Cards = append(st.Cards,
			state.BoardCard{ID: "GH-PR-77", Number: 77, Title: "Old PR", Column: "in-progress", Type: "pr", Branch: "claude/x",
				Milestone: "v0.4.15", MilestoneDescription: "Order: #609 -> #610", Claims: []int{609}, Review: rec,
				Rejections: rejections, RoundsContinue: 2, Forge: "github"},
			state.BoardCard{ID: "GH-609", Number: 609, Title: "Old issue", Column: "backlog", Type: "issue", Branch: "claude/y",
				Milestone: "v0.4.15", DependsOn: []int{602}, Forge: "github"},
		)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	gh := func(event string) map[string]string { return map[string]string{"X-GitHub-Event": event} }

	// D2 skips: each answers 200 with no card and changes nothing.
	before, _ := state.Load(dir)
	for name, tc := range map[string]struct {
		headers map[string]string
		payload string
	}{
		"comment on a pull request":             {gh("issue_comment"), `{"action":"created","issue":{"number":77,"title":"Old PR","state":"open","pull_request":{"url":"x"}}}`},
		"issues event for a pull request":       {gh("issues"), `{"action":"edited","issue":{"number":77,"title":"Stray","state":"open","pull_request":{"url":"x"}}}`},
		"deleted issue":                         {gh("issues"), `{"action":"deleted","issue":{"number":609,"title":"Gone","state":"open"}}`},
		"review comment edit on a pull request": {gh("pull_request_review_comment"), `{"action":"edited","pull_request":{"number":77,"title":"Stray","state":"closed","head":{"ref":"claude/x"}}}`},
		"ping":                                  {gh("ping"), `{"zen":"hi","hook_id":1}`},
		"no event header":                       {nil, `{"action":"opened","issue":{"number":610,"title":"Headerless","state":"open"}}`},
	} {
		code, body := postWebhook(t, h, "github", secret, tc.headers, tc.payload)
		if code != http.StatusOK || body["card"] != nil {
			t.Fatalf("%s: got %d card=%v, want 200 and no card", name, code, body["card"])
		}
		after, _ := state.Load(dir)
		if !reflect.DeepEqual(cardsByID(before.Cards), cardsByID(after.Cards)) {
			t.Fatalf("%s: cards changed: before %+v after %+v", name, before.Cards, after.Cards)
		}
	}
	// The skip runs after authentication: an unsigned skipped event is still refused.
	if code, _ := postWebhook(t, h, "github", "", gh("ping"), `{"zen":"hi"}`); code != http.StatusUnauthorized {
		t.Fatalf("unsigned ping: got %d, want 401", code)
	}

	// D1: a pull request synchronize takes the payload's fields and keeps the synced ones.
	code, _ := postWebhook(t, h, "github", secret, gh("pull_request"),
		`{"action":"synchronize","pull_request":{"number":77,"title":"New PR","state":"open","draft":false,"html_url":"https://example.test/pr/77","head":{"ref":"claude/x2","sha":"feedbee"},"labels":[{"name":"bug"}]}}`)
	if code != http.StatusOK {
		t.Fatalf("pull_request synchronize: got %d", code)
	}
	pr, _ := cardByID(t, dir, "GH-PR-77")
	if pr.Title != "New PR" || pr.Column != "in-review" || pr.HeadSHA != "feedbee" || pr.Branch != "claude/x2" ||
		!reflect.DeepEqual(pr.Labels, []string{"bug"}) || pr.URL != "https://example.test/pr/77" {
		t.Fatalf("PR card did not take the payload's fields: %+v", pr)
	}
	if pr.Milestone != "v0.4.15" || pr.MilestoneDescription != "Order: #609 -> #610" || !reflect.DeepEqual(pr.Claims, []int{609}) ||
		!reflect.DeepEqual(pr.Review, rec) || !reflect.DeepEqual(pr.Rejections, rejections) || pr.RoundsContinue != 2 {
		t.Fatalf("PR card lost synced fields: %+v", pr)
	}

	// D1: an issue labeled takes column, title and labels, and keeps its dependencies, milestone and branch.
	code, _ = postWebhook(t, h, "github", secret, gh("issues"),
		`{"action":"labeled","issue":{"number":609,"title":"New issue","state":"open","labels":[{"name":"status:blocked"}]}}`)
	if code != http.StatusOK {
		t.Fatalf("issues labeled: got %d", code)
	}
	iss, _ := cardByID(t, dir, "GH-609")
	if iss.Title != "New issue" || iss.Column != "blocked" || !reflect.DeepEqual(iss.Labels, []string{"status:blocked"}) {
		t.Fatalf("issue card did not take the payload's fields: %+v", iss)
	}
	if !reflect.DeepEqual(iss.DependsOn, []int{602}) || iss.Milestone != "v0.4.15" || iss.Branch != "claude/y" {
		t.Fatalf("issue card lost synced fields: %+v", iss)
	}

	// Gitea's spelling, with only X-Gitea-Event, creates a new card.
	code, body := postWebhook(t, h, "gitea", secret, map[string]string{"X-Gitea-Event": "pull_request"},
		`{"action":"synchronized","pull_request":{"number":5,"title":"Gitea PR","state":"open","head":{"ref":"codex/z","sha":"c0ffee"}}}`)
	if code != http.StatusOK || body["card"] == nil {
		t.Fatalf("gitea synchronized: got %d card=%v", code, body["card"])
	}
	if gt, ok := cardByID(t, dir, "GT-PR-5"); !ok || gt.HeadSHA != "c0ffee" {
		t.Fatalf("gitea card: %+v ok=%v", gt, ok)
	}
}

func cardsByID(cards []state.BoardCard) map[string]state.BoardCard {
	out := make(map[string]state.BoardCard, len(cards))
	for _, c := range cards {
		c.UpdatedAt = c.UpdatedAt.UTC()
		out[c.ID] = c
	}
	return out
}

// Unsigned webhooks are taken only from a loopback, loopback-addressed, non-cross-site request (#609).
//
// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
func TestUnsignedWebhookLoopbackOnly(t *testing.T) {
	t.Setenv("ATEAM_WEBHOOK_SECRET", "")
	dir := t.TempDir()
	srv, err := NewServer(dir)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	srv.allowUnsignedWebhooks = true
	h := srv.Handler()
	// An https link: since #473 a javascript: card URL is refused by UpsertCard whatever the transport.
	payload := `{"action":"opened","issue":{"number":8,"title":"Unsigned","state":"open","html_url":"https://github.com/o/r/issues/8"}}`

	for name, mod := range map[string]func(*http.Request){
		"cross-site browser POST": func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
		"non-loopback peer":       func(r *http.Request) { r.RemoteAddr = "10.0.0.2:5000" },
		"foreign Origin":          func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") },
		"rebound Host":            func(r *http.Request) { r.Host = "evil.example:8420" },
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", bytes.NewReader([]byte(payload)))
		req.RemoteAddr = "127.0.0.1:40000"
		req.Host = testBoardHost
		req.Header.Set("Content-Type", "text/plain")
		req.Header.Set("X-GitHub-Event", "issues")
		mod(req)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s: got %d, want 403: %s", name, rec.Code, rec.Body.String())
		}
		if _, ok := cardByID(t, dir, "GH-8"); ok {
			t.Fatalf("%s: refused request stored a card", name)
		}
	}

	code, _ := postWebhook(t, h, "github", "", map[string]string{"X-GitHub-Event": "issues"}, payload)
	if code != http.StatusOK {
		t.Fatalf("loopback unsigned webhook: got %d, want 200", code)
	}
	if _, ok := cardByID(t, dir, "GH-8"); !ok {
		t.Fatal("loopback unsigned webhook stored no card")
	}
}

// Board reads refuse a request the browser marks cross-site (#609).
//
// spec: openspec/specs/harness/spec.md#Requirement: Constant-time forge webhook verification and rate limiting
func TestReadRefusesCrossSite(t *testing.T) {
	t.Setenv("ATEAM_API_TOKEN", "")
	srv, err := NewServer(t.TempDir())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h := srv.Handler()
	for site, want := range map[string]int{"cross-site": http.StatusForbidden, "same-origin": http.StatusOK} {
		req := httptest.NewRequest(http.MethodGet, testBoardURL+"/api/state", nil)
		req.RemoteAddr = "127.0.0.1:40000"
		req.Header.Set("Sec-Fetch-Site", site)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("Sec-Fetch-Site %s: got %d, want %d", site, rec.Code, want)
		}
	}
}
