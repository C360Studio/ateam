package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

type webhookLimiter struct {
	mu        sync.Mutex
	hits      map[string][]time.Time
	limit     int
	window    time.Duration
	lastSweep time.Time
}

func newWebhookLimiter(limit int, window time.Duration) *webhookLimiter {
	return &webhookLimiter{
		hits:   make(map[string][]time.Time),
		limit:  limit,
		window: window,
	}
}

func (l *webhookLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := now.Add(-l.window)
	// #474: a lazy sweep, at most once per window, drops clients with no hit inside it. With no further calls an
	// expired entry stays until the next due sweep; no timer runs.
	if now.Sub(l.lastSweep) >= l.window {
		for key, times := range l.hits {
			if len(times) == 0 || !times[len(times)-1].After(cutoff) {
				delete(l.hits, key)
			}
		}
		l.lastSweep = now
	}
	valid := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	if len(valid) >= l.limit {
		l.hits[key] = valid
		return false
	}
	l.hits[key] = append(valid, now)
	return true
}

// replayMemory remembers the digests of the last successfully handled webhook bodies, oldest evicted first. The
// caller guards it with Server.mu.
// shortcut: replay memory is the last 1024 bodies in process memory, persist it or check payload timestamps if replays beyond that are seen
type replayMemory struct {
	order [][sha256.Size]byte
	seen  map[[sha256.Size]byte]bool
	size  int
}

func newReplayMemory(size int) *replayMemory {
	return &replayMemory{seen: make(map[[sha256.Size]byte]bool), size: size}
}

func (m *replayMemory) has(digest [sha256.Size]byte) bool { return m.seen[digest] }

func (m *replayMemory) record(digest [sha256.Size]byte) {
	if m.seen[digest] {
		return
	}
	if len(m.order) == m.size {
		delete(m.seen, m.order[0])
		m.order = m.order[1:]
	}
	m.order = append(m.order, digest)
	m.seen[digest] = true
}

// VerifyWebhookSignature validates a GitHub (sha256=<hex>) or Gitea (<hex>) HMAC-SHA256 signature in constant time.
func VerifyWebhookSignature(payload, secret []byte, sigHeader string) bool {
	if len(secret) == 0 || strings.TrimSpace(sigHeader) == "" {
		return false
	}
	cleaned := strings.TrimSpace(sigHeader)
	cleaned = strings.TrimPrefix(cleaned, "sha256=")
	expected, err := hex.DecodeString(cleaned)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	return hmac.Equal(mac.Sum(nil), expected)
}

type webhookEventPayload struct {
	Action string `json:"action"`
	Issue  *struct {
		Number  int    `json:"number"`
		Title   string `json:"title"`
		State   string `json:"state"`
		HTMLURL string `json:"html_url"`
		Labels  []struct {
			Name string `json:"name"`
		} `json:"labels"`
		// PullRequest is set when the issue object is a pull request, as in a comment on one (#609).
		PullRequest *struct{} `json:"pull_request"`
	} `json:"issue,omitempty"`
	PullRequest *struct {
		Number  int    `json:"number"`
		Title   string `json:"title"`
		State   string `json:"state"`
		Draft   bool   `json:"draft"`
		Merged  bool   `json:"merged"`
		HTMLURL string `json:"html_url"`
		Head    struct {
			Ref string `json:"ref"`
			SHA string `json:"sha,omitempty"`
		} `json:"head"`
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
	} `json:"pull_request,omitempty"`
}

func (s *Server) handleWebhook(forge string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		clientIP := extractClientIP(r.RemoteAddr)
		if !s.limiter.allow(clientIP, time.Now()) {
			writeError(w, http.StatusTooManyRequests, "webhook rate limit exceeded (60 req/min)")
			return
		}

		body, ok := readBody(w, r)
		if !ok {
			return
		}

		secret := strings.TrimSpace(s.webhookSecret)
		if secret == "" {
			secret = strings.TrimSpace(os.Getenv("ATEAM_WEBHOOK_SECRET"))
		}
		if secret == "" {
			if !s.allowUnsignedWebhooks && strings.TrimSpace(os.Getenv("ATEAM_ALLOW_UNSIGNED_WEBHOOKS")) != "1" {
				writeError(w, http.StatusUnauthorized, "webhook secret is required (set ATEAM_WEBHOOK_SECRET)")
				return
			}
			// #609: an unsigned webhook proves nothing about its sender, so take it only from this machine: a page
			// the user visits can POST to 127.0.0.1 (stopped by the cross-site check) or re-point its own name there
			// (stopped by the loopback Host and Origin check), and a LAN peer can POST directly (the peer check).
			if !isLoopbackRequest(r.RemoteAddr) || !loopbackAddressed(r) || isCrossSite(r) {
				writeError(w, http.StatusForbidden, "unsigned webhooks are accepted only from a loopback, non-cross-site request")
				return
			}
		} else {
			sig := r.Header.Get("X-Gitea-Signature")
			if sig == "" {
				sig = r.Header.Get("X-Hub-Signature-256")
			}
			if !VerifyWebhookSignature(body, []byte(secret), sig) {
				writeError(w, http.StatusUnauthorized, "invalid webhook HMAC-SHA256 signature")
				return
			}
		}

		var ev webhookEventPayload
		if err := json.Unmarshal(body, &ev); err != nil {
			writeError(w, http.StatusBadRequest, "invalid webhook JSON")
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		// #474: under the same mu, check, apply, then record, so of identical deliveries arriving together exactly one
		// applies. Identity is the authenticated body: the delivery-ID and event headers are not signed.
		digest := sha256.Sum256(body)
		if s.replays.has(digest) {
			writeJSON(w, http.StatusOK, map[string]any{"forge": forge, "duplicate": true})
			return
		}

		st, err := state.Refresh(r.Context(), s.repoRoot, false)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		var updated *state.BoardCard
		event := r.Header.Get("X-GitHub-Event") // Gitea sends it too, beside X-Gitea-Event.
		if event == "" {
			event = r.Header.Get("X-Gitea-Event")
		}
		if card, ok := cardFromWebhook(event, ev, forge); ok {
			if _, err := state.Update(s.repoRoot, func(cur *state.State) error {
				c, err := cur.UpsertCard(patchWebhookCard(cur.Cards, card))
				if err != nil {
					return err
				}
				updated = &c
				return nil
			}); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}

		// Recorded only once handling succeeded: a refresh or write failure above records nothing, so a retry applies.
		s.replays.record(digest)
		// #460: Refresh no longer fails on a Hold scan error, so an unavailable scan must still refuse.
		mergeAllowed := len(st.Holds) == 0 && st.HoldScanError == ""
		writeJSON(w, http.StatusOK, map[string]any{
			"forge":         forge,
			"card":          updated,
			"merge_allowed": mergeAllowed,
			"active_holds":  len(st.Holds),
			// active_holds is the cached count while a scan error stands; this says it is not current.
			"hold_scan_error": st.HoldScanError,
		})
	}
}

// webhookActions are the issue and pull request actions that change a card's title, state, labels or head on
// GitHub (octokit/webhooks payload schemas) or Gitea (modules/structs/hook.go HookIssueAction). Any other action,
// such as deleted, transferred or assigned, is left to the next sync (#609).
var webhookActions = map[string]bool{
	"opened": true, "edited": true, "closed": true, "reopened": true,
	"labeled": true, "unlabeled": true, // GitHub
	"label_updated": true, "label_cleared": true, // Gitea
	"synchronize": true, "ready_for_review": true, "converted_to_draft": true, // GitHub pull requests
	"synchronized": true, // Gitea pull requests
}

// patchWebhookCard returns card merged onto the cached card with its ID, if any: a webhook carries only the
// fields below, so the milestone, dependencies, claims and review records the last sync wrote stay (#609).
func patchWebhookCard(cards []state.BoardCard, card state.BoardCard) state.BoardCard {
	for _, cur := range cards {
		if cur.ID != card.ID {
			continue
		}
		cur.Title, cur.Column, cur.Labels, cur.URL, cur.Forge = card.Title, card.Column, card.Labels, card.URL, card.Forge
		if card.Type == "pr" {
			cur.Branch, cur.Merged, cur.HeadSHA = card.Branch, card.Merged, card.HeadSHA
		}
		return cur
	}
	return card
}

func cardFromWebhook(event string, ev webhookEventPayload, forge string) (state.BoardCard, bool) {
	if !webhookActions[ev.Action] {
		return state.BoardCard{}, false
	}
	prefix := "GH"
	if forge == "gitea" {
		prefix = "GT"
	}
	if event == "pull_request" && ev.PullRequest != nil && ev.PullRequest.Number > 0 {
		pr := ev.PullRequest
		var labels []string
		for _, l := range pr.Labels {
			if l.Name != "" {
				labels = append(labels, l.Name)
			}
		}
		col := "in-review"
		if pr.Merged || strings.EqualFold(pr.State, "closed") {
			col = "done"
		} else if pr.Draft {
			col = "in-progress"
		}
		return state.BoardCard{
			ID:      fmt.Sprintf("%s-PR-%d", prefix, pr.Number),
			Number:  pr.Number,
			Title:   pr.Title,
			Column:  col,
			Type:    "pr",
			Merged:  pr.Merged || strings.EqualFold(pr.State, "merged"),
			HeadSHA: strings.TrimSpace(pr.Head.SHA),
			Labels:  labels,
			Branch:  pr.Head.Ref,
			Forge:   forge,
			URL:     pr.HTMLURL,
		}, true
	}
	if event == "issues" && ev.Issue != nil && ev.Issue.Number > 0 && ev.Issue.PullRequest == nil {
		iss := ev.Issue
		var labels []string
		col := "backlog"
		for _, l := range iss.Labels {
			if l.Name != "" {
				labels = append(labels, l.Name)
			}
			switch strings.ToLower(l.Name) {
			case "status:needs-decision":
				col = "needs-decision"
			case "status:blocked":
				col = "blocked"
			}
		}
		if strings.EqualFold(iss.State, "closed") {
			col = "done"
		}
		return state.BoardCard{
			ID:     fmt.Sprintf("%s-%d", prefix, iss.Number),
			Number: iss.Number,
			Title:  iss.Title,
			Column: col,
			Type:   "issue",
			Labels: labels,
			Forge:  forge,
			URL:    iss.HTMLURL,
		}, true
	}
	return state.BoardCard{}, false
}

func extractClientIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddr))
	if err == nil && host != "" {
		return host
	}
	if remoteAddr != "" {
		return remoteAddr
	}
	return "local"
}
