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

// Gitea serves one page of comments on an unpaged call, so a long PR's third rejection sits on a later page.
//
// spec: model-review / Owner decision after the third rejecting review
func TestGiteaSyncPagesPRCommentsForRejections(t *testing.T) {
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
		if len(c.Rejections) != 3 || c.Rejections[2].RecordComment != want || c.Rejections[2].URL != "https://gitea.test/o/r/pulls/7#issuecomment-3" {
			t.Fatalf("rejections = %+v, want three, the last %+v from page 2", c.Rejections, want)
		}
		if c.Review == nil || c.Review.SHA != "5555555" {
			t.Fatalf("newest record = %+v, want the one on page 2", c.Review)
		}
		return
	}
	t.Fatalf("no card for PR #7 in %+v", cards)
}

// threeRejections is a cached PR card as the last full comments read left it: three REQUEST CHANGES records, a
// continue line naming 2, and the newest record's and handoff's links.
func threeRejections(id string) BoardCard {
	var rounds []ReviewRound
	for _, sha := range []string{"1111111", "2222222", "5555555"} {
		rec, _ := review.ParseRecordComment(rejectAt(sha))
		rounds = append(rounds, ReviewRound{RecordComment: rec, URL: "https://example.test/" + sha})
	}
	newest := rounds[2].RecordComment
	return BoardCard{ID: id, Type: "pr", Number: 7, Column: "in-progress",
		Review: &newest, ReviewURL: "https://example.test/5555555", HandoffURL: "https://example.test/handoff",
		Rejections: rounds, RoundsContinue: 2}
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

// rejectionSHAs lists a card's REQUEST CHANGES shas, oldest first.
func rejectionSHAs(c BoardCard) []string {
	var shas []string
	for _, r := range c.Rejections {
		shas = append(shas, r.SHA)
	}
	return shas
}

// A failed or short comments read keeps the last full read's review fields; a full read, even an empty one,
// replaces them.
//
// spec: model-review / Owner decision after the third rejecting review
func TestMergeForgeCardsKeepsReviewFieldsOnUnreadComments(t *testing.T) {
	cached := threeRejections("GH-PR-7")
	want := []string{"1111111", "2222222", "5555555"}

	unread := mergeOver(t, cached, []BoardCard{{ID: "GH-PR-7", Type: "pr", Number: 7, Column: "review", Title: "new title", CommentsUnread: true}}, ForgeGitHub)
	if !reflect.DeepEqual(rejectionSHAs(unread), want) || unread.RoundsContinue != 2 || unread.Review == nil || unread.Review.SHA != "5555555" ||
		unread.ReviewURL != "https://example.test/5555555" || unread.HandoffURL != "https://example.test/handoff" {
		t.Fatalf("after an unread sync: rejections %v, continue %d, review %+v, links %q %q; want %v, 2, 5555555 and both links",
			rejectionSHAs(unread), unread.RoundsContinue, unread.Review, unread.ReviewURL, unread.HandoffURL, want)
	}
	// The sync's own fields still update.
	if unread.Title != "new title" || unread.Column != "review" {
		t.Fatalf("after an unread sync: title %q column %q, want the synced ones", unread.Title, unread.Column)
	}

	full := mergeOver(t, cached, []BoardCard{{ID: "GH-PR-7", Type: "pr", Number: 7, Column: "review"}}, ForgeGitHub)
	if full.Rejections != nil || full.RoundsContinue != 0 || full.Review != nil || full.ReviewURL != "" || full.HandoffURL != "" {
		t.Fatalf("after a full empty read: %+v, want no review fields", full)
	}
}

// #611: a GitHub sync whose comments call fails, or answers with unparseable JSON, over a cache holding three
// rejections still leaves three for ateam review request's three-round stop.
//
// spec: model-review / Owner decision after the third rejecting review
func TestGitHubSyncUnreadPRCommentsKeepRejections(t *testing.T) {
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
			got := mergeOver(t, threeRejections("GH-PR-7"), cards, ForgeGitHub)
			if want := []string{"1111111", "2222222", "5555555"}; !reflect.DeepEqual(rejectionSHAs(got), want) || got.RoundsContinue != 2 {
				t.Fatalf("rejections %v, continue %d; want %v, 2", rejectionSHAs(got), got.RoundsContinue, want)
			}
		})
	}
}

// #611: a Gitea sync whose paged comments read stops short (page 2 errors), or whose unpaged read errors, keeps the
// cached rejections instead of storing the partial list.
//
// spec: model-review / Owner decision after the third rejecting review
func TestGiteaSyncUnreadPRCommentsKeepRejections(t *testing.T) {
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
			got := mergeOver(t, threeRejections("GT-PR-7"), cards, ForgeGitea)
			if want := []string{"1111111", "2222222", "5555555"}; !reflect.DeepEqual(rejectionSHAs(got), want) || got.RoundsContinue != 2 {
				t.Fatalf("rejections %v, continue %d; want %v, 2", rejectionSHAs(got), got.RoundsContinue, want)
			}
		})
	}
}

// #611: the tea fallback reads no PR comments, so its PR cards keep the cached review fields.
//
// spec: model-review / Owner decision after the third rejecting review
func TestTeaSyncKeepsCachedRejections(t *testing.T) {
	root := reviewRepo(t)
	installForgeCLI(t, "tea", "case \"$*\" in\n"+
		"'pulls list'*) printf '%s' '[{\"number\":7,\"title\":\"PR 7\",\"state\":\"open\",\"head\":{\"ref\":\"claude/pr-7\"}}]';;\n"+
		"*) printf '[]';;\nesac\n")
	cards, err := fetchTeaCLICards(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	got := mergeOver(t, threeRejections("GT-PR-7"), cards, ForgeGitea)
	if want := []string{"1111111", "2222222", "5555555"}; !reflect.DeepEqual(rejectionSHAs(got), want) {
		t.Fatalf("rejections %v, want %v", rejectionSHAs(got), want)
	}
}
