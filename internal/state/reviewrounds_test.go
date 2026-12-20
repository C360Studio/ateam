package state

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/c360studio/ateam/internal/review"
)

func rejectAt(sha string) string {
	return "reviewed-by: codex (gpt-6-astra, xhigh)\nReviewed at " + sha + "\nVerdict: REQUEST CHANGES\nfindings"
}

// spec: model-review / Owner decision after the third rejecting review
func TestReviewRounds(t *testing.T) {
	approve := "reviewed-by: codex (gpt-6-astra, xhigh)\nReviewed at 3333333\nVerdict: APPROVE"
	noVerdict := "reviewed-by: codex (gpt-6-astra, xhigh)\nReviewed at 4444444\nlooks fine"
	for _, tc := range []struct {
		name    string
		bodies  []string
		shas    []string
		allowed int
	}{
		{"none", []string{"thanks", "Reviewed at 1111111 by nobody"}, nil, 0},
		// Only REQUEST CHANGES records count, oldest first; an approval or a record with no verdict between them does not.
		{"rejections only", []string{rejectAt("1111111"), approve, rejectAt("2222222"), noVerdict, rejectAt("5555555")}, []string{"1111111", "2222222", "5555555"}, 0},
		{"continue line", []string{rejectAt("1111111"), "Owner: go on.\nreview-rounds-continue: 3\n"}, []string{"1111111"}, 3},
		{"newest line wins", []string{"review-rounds-continue: 4", "  Review-Rounds-Continue:  3  "}, nil, 3},
		{"fenced line ignored", []string{"```\nreview-rounds-continue: 3\n```"}, nil, 0},
		{"tilde fence ignored", []string{"~~~text\nreview-rounds-continue: 3\n~~~"}, nil, 0},
		{"not a number", []string{"review-rounds-continue: three", "review-rounds-continue: 0", "review-rounds-continue: -3"}, nil, 0},
		{"mid-line mention ignored", []string{"post review-rounds-continue: 3 to go on"}, nil, 0},
		// A reviewer's record never lifts the stop on its own rounds.
		{"line inside a record ignored", []string{rejectAt("1111111") + "\nreview-rounds-continue: 1"}, []string{"1111111"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var comments []forgeComment
			for i, b := range tc.bodies {
				comments = append(comments, forgeComment{Body: b, URL: "https://example.test/c/" + string(rune('a'+i))})
			}
			rounds, allowed := reviewRounds(comments)
			var shas []string
			for _, r := range rounds {
				if r.Verdict != "REQUEST CHANGES" || r.Agent != "codex" || !strings.HasPrefix(r.URL, "https://example.test/c/") {
					t.Fatalf("round = %+v, want a codex REQUEST CHANGES record with its link", r)
				}
				shas = append(shas, r.SHA)
			}
			if !reflect.DeepEqual(shas, tc.shas) || allowed != tc.allowed {
				t.Fatalf("rejections %v, continue %d; want %v, %d", shas, allowed, tc.shas, tc.allowed)
			}
		})
	}
}

// Gitea may serve one page of comments on an unpaged call, so a long PR's newest record sits on a later page.
//
// spec: harness / Review record in the forge cache and pickup
func TestGiteaSyncPagesPRCommentsForNewestRecord(t *testing.T) {
	root := reviewRepo(t)
	pages := map[string][]map[string]string{
		"":  {{"body": rejectAt("1111111")}, {"body": rejectAt("2222222")}},
		"1": {{"body": rejectAt("1111111")}, {"body": rejectAt("2222222")}},
		"2": {{"body": rejectAt("5555555"), "html_url": "https://gitea.test/o/r/pulls/7#issuecomment-3"}},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case strings.HasSuffix(r.URL.Path, "/issues/7/comments"):
			page := pages[q.Get("page")]
			if page == nil {
				page = []map[string]string{}
			}
			_ = json.NewEncoder(w).Encode(page)
		case strings.HasSuffix(r.URL.Path, "/pulls") && q.Get("state") == "open" && q.Get("page") == "1":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"number": 7, "title": "PR 7", "state": "open", "comments": 3, "head": map[string]string{"ref": "claude/pr-7", "sha": "fedcba9"}},
			})
		default:
			_ = json.NewEncoder(w).Encode([]map[string]any{})
		}
	}))
	t.Cleanup(srv.Close)
	cards, err := SyncForgeBoard(context.Background(), root, ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "o", Repo: "r"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cards {
		if c.ID != "GT-PR-7" {
			continue
		}
		want := review.RecordComment{SHA: "5555555", Verdict: "REQUEST CHANGES", Agent: "codex", Model: "gpt-6-astra", Effort: "xhigh"}
		if c.Review == nil || *c.Review != want || c.ReviewURL != "https://gitea.test/o/r/pulls/7#issuecomment-3" {
			t.Fatalf("newest record = %+v at %q, want %+v from page 2", c.Review, c.ReviewURL, want)
		}
		return
	}
	t.Fatalf("no card for PR #7 in %+v", cards)
}

// recordedCard is a cached PR card as the last full comments read left it: the newest record, and the links of it and
// of the handoff.
func recordedCard(id string) BoardCard {
	newest, _ := review.ParseRecordComment(rejectAt("5555555"))
	return BoardCard{ID: id, Type: "pr", Number: 7, Column: "in-progress",
		Review: &newest, ReviewURL: "https://example.test/5555555", HandoffURL: "https://example.test/handoff"}
}

// mergeOver merges synced into a state whose cache already holds cached, as every sync caller does, and returns
// the merged card with cached's ID.
func mergeOver(t *testing.T, cached BoardCard, synced []BoardCard, provider ForgeProvider) BoardCard {
	t.Helper()
	cached.Forge = string(provider)
	st := &State{Cards: []BoardCard{cached}}
	st.MergeForgeCards(synced, provider)
	for _, c := range st.Cards {
		if c.ID == cached.ID {
			return c
		}
	}
	t.Fatalf("no card %s after merge: %+v", cached.ID, st.Cards)
	return BoardCard{}
}

// A failed or short comments read keeps the last full read's review fields; a full read, even an empty one,
// replaces them.
//
// spec: harness / Review record in the forge cache and pickup
func TestMergeForgeCardsKeepsReviewFieldsOnUnreadComments(t *testing.T) {
	cached := recordedCard("GH-PR-7")

	unread := mergeOver(t, cached, []BoardCard{{ID: "GH-PR-7", Type: "pr", Number: 7, Column: "review", Title: "new title", CommentsUnread: true}}, ForgeGitHub)
	if unread.Review == nil || unread.Review.SHA != "5555555" ||
		unread.ReviewURL != "https://example.test/5555555" || unread.HandoffURL != "https://example.test/handoff" {
		t.Fatalf("after an unread sync: review %+v, links %q %q; want 5555555 and both links", unread.Review, unread.ReviewURL, unread.HandoffURL)
	}
	// The sync's own fields still update.
	if unread.Title != "new title" || unread.Column != "review" {
		t.Fatalf("after an unread sync: title %q column %q, want the synced ones", unread.Title, unread.Column)
	}

	full := mergeOver(t, cached, []BoardCard{{ID: "GH-PR-7", Type: "pr", Number: 7, Column: "review"}}, ForgeGitHub)
	if full.Review != nil || full.ReviewURL != "" || full.HandoffURL != "" {
		t.Fatalf("after a full empty read: %+v, want no review fields", full)
	}
}

// #611: a GitHub sync whose comments call fails, or answers with unparseable JSON, keeps the
// cached record.
//
// spec: harness / Review record in the forge cache and pickup
func TestGitHubSyncUnreadPRCommentsKeepRecord(t *testing.T) {
	for name, view := range map[string]string{"call fails": "exit 1", "bad JSON": "printf '%s' 'not json'"} {
		t.Run(name, func(t *testing.T) {
			root := reviewRepo(t)
			installForgeCLI(t, "gh", "case \"$*\" in\n"+
				"'pr list --state open'*) printf '%s' '[{\"number\":7,\"title\":\"PR 7\",\"state\":\"OPEN\",\"headRefName\":\"claude/pr-7\"}]';;\n"+
				"'pr view 7'*) "+view+";;\n"+
				"*) printf '[]';;\nesac\n")
			cards, err := SyncForgeBoard(context.Background(), root, ForgeConfig{Provider: ForgeGitHub})
			if err != nil {
				t.Fatal(err)
			}
			got := mergeOver(t, recordedCard("GH-PR-7"), cards, ForgeGitHub)
			if got.Review == nil || got.Review.SHA != "5555555" {
				t.Fatalf("newest record = %+v, want the cached 5555555", got.Review)
			}
		})
	}
}

// #611: a Gitea sync whose paged comments read stops short (page 2 errors), or whose unpaged read errors, keeps the
// cached record instead of an older one from the partial list.
//
// spec: harness / Review record in the forge cache and pickup
func TestGiteaSyncUnreadPRCommentsKeepRecord(t *testing.T) {
	for name, count := range map[string]int{"short paged read": 3, "unpaged read errors": 0} {
		t.Run(name, func(t *testing.T) {
			root := reviewRepo(t)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				switch {
				case strings.HasSuffix(r.URL.Path, "/issues/7/comments") && q.Get("page") == "1":
					// Page 1 holds only one of the three records; the others sit behind a page that errors.
					_ = json.NewEncoder(w).Encode([]map[string]string{{"body": rejectAt("1111111")}})
				case strings.HasSuffix(r.URL.Path, "/issues/7/comments"):
					http.Error(w, "boom", http.StatusInternalServerError)
				case strings.HasSuffix(r.URL.Path, "/pulls") && q.Get("state") == "open" && q.Get("page") == "1":
					_ = json.NewEncoder(w).Encode([]map[string]any{
						{"number": 7, "title": "PR 7", "state": "open", "comments": count, "head": map[string]string{"ref": "claude/pr-7"}},
					})
				default:
					_ = json.NewEncoder(w).Encode([]map[string]any{})
				}
			}))
			t.Cleanup(srv.Close)
			cards, err := SyncForgeBoard(context.Background(), root, ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "o", Repo: "r"})
			if err != nil {
				t.Fatal(err)
			}
			got := mergeOver(t, recordedCard("GT-PR-7"), cards, ForgeGitea)
			if got.Review == nil || got.Review.SHA != "5555555" {
				t.Fatalf("newest record = %+v, want the cached 5555555", got.Review)
			}
		})
	}
}
