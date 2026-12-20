package state

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/c360studio/ateam/internal/review"
)

// commentsJSON is a forge's answer to a comments read: one page holding bodies, oldest first.
func commentsJSON(t *testing.T, bodies ...string) string {
	t.Helper()
	page := []map[string]string{}
	for _, b := range bodies {
		page = append(page, map[string]string{"body": b, "html_url": "https://forge.test/" + b[max(0, len(b)-3):]})
	}
	data, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

var readPolicy = review.Policy{ModelTiers: review.ModelTiers{Frontier: []string{"codex:gpt-6-astra"}}}

// checkRounds compares what a read returned with the rejected shas, the continue count and the newest record's sha, or
// with a failure naming wantErr.
func checkRounds(t *testing.T, got ReviewRounds, err error, shas []string, allowed int, newest, wantErr string) {
	t.Helper()
	if wantErr != "" {
		if err == nil || !strings.Contains(err.Error(), "read the comments of pull request #7: ") || !strings.Contains(err.Error(), wantErr) || !reflect.DeepEqual(got, ReviewRounds{}) {
			t.Fatalf("read = %+v, %v; want nothing and an error naming %q", got, err, wantErr)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	var gotSHAs []string
	for _, r := range got.Rejections {
		gotSHAs = append(gotSHAs, r.SHA)
		if r.URL == "" {
			t.Fatalf("rejection %+v has no link", r)
		}
	}
	gotNewest := ""
	if got.Review != nil {
		gotNewest = got.Review.SHA
	}
	if !reflect.DeepEqual(gotSHAs, shas) || got.Continue != allowed || gotNewest != newest {
		t.Fatalf("rejections %v, continue %d, newest %q; want %v, %d, %q", gotSHAs, got.Continue, gotNewest, shas, allowed, newest)
	}
}

// spec: model-review / Owner decision after the third rejecting review
// spec: model-review / Re-review to the reviewing session
func TestReadReviewRoundsGitHub(t *testing.T) {
	approve := "reviewed-by: codex (gpt-6-astra, xhigh)\nReviewed at 3333333\nVerdict: APPROVE"
	page1, page2 := commentsJSON(t, "hi", rejectAt("1111111"), rejectAt("2222222")), commentsJSON(t, rejectAt("5555555"), "review-rounds-continue: 3", approve)
	for _, tc := range []struct {
		name, answer string
		exit         int
		shas         []string
		allowed      int
		newest, err  string
	}{
		{"two pages", page1 + page2, 0, []string{"1111111", "2222222", "5555555"}, 3, "3333333", ""},
		{"no comments", "[]", 0, nil, 0, "", ""},
		{"fails", "", 1, nil, 0, "", "HTTP 403"},
		{"fails after a page", page1, 1, nil, 0, "", "HTTP 403"},
		{"null", "null", 0, nil, 0, "", "something other than a list of comments"},
		{"null after a page", page1 + "null", 0, nil, 0, "", "something other than a list of comments"},
		{"empty", "", 0, nil, 0, "", "something other than a list of comments"},
		{"an object", `{"message":"x"}`, 0, nil, 0, "", "something other than a list of comments"},
		{"a null entry", "[null]", 0, nil, 0, "", "something other than a list of comments"},
		{"a null entry on page two", page1 + "[null]", 0, nil, 0, "", "something other than a list of comments"},
		{"an entry with no body", `[{"html_url":"u"}]`, 0, nil, 0, "", "something other than a list of comments"},
		{"a null body", `[{"body":null}]`, 0, nil, 0, "", "something other than a list of comments"},
		{"text after the lists", page1 + page2 + "oops", 0, nil, 0, "", "something other than a list of comments"},
		{"an empty body and empty pages", "[]" + page1 + "[]" + `[{"body":""}]` + "\n", 0, []string{"1111111", "2222222"}, 0, "2222222", ""},
		{"cut short", page1[:len(page1)-1], 0, nil, 0, "", "something other than a list of comments"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FAKE_ANSWER", tc.answer)
			t.Setenv("FAKE_EXIT", map[int]string{0: "", 1: "1"}[tc.exit])
			log := installForgeCLI(t, "gh", "printf '%s' \"$FAKE_ANSWER\"\n[ -z \"$FAKE_EXIT\" ] || { echo 'gh: Forbidden (HTTP 403)' >&2; exit 1; }\n")
			got, err := ReadReviewRounds(context.Background(), review.ForgeConfig{Provider: "github", Owner: "cfg", Repo: "ignored"}, 7, readPolicy)
			checkRounds(t, got, err, tc.shas, tc.allowed, tc.newest, tc.err)
			// gh picks the repository, as it does for the description read, so the call names none.
			calls, err := os.ReadFile(log)
			if err != nil || string(calls) != "api --paginate repos/{owner}/{repo}/issues/7/comments?per_page=100\n" {
				t.Fatalf("gh calls = %q, %v", calls, err)
			}
		})
	}
}

// spec: model-review / Owner decision after the third rejecting review
// spec: model-review / Re-review to the reviewing session
func TestReadReviewRoundsGitea(t *testing.T) {
	three := commentsJSON(t, rejectAt("1111111"), rejectAt("2222222"), rejectAt("5555555"))
	for _, tc := range []struct {
		name, answer, total string
		status              int
		token               string
		shas                []string
		newest, err         string
	}{
		{"all", three, "3", 200, "", []string{"1111111", "2222222", "5555555"}, "5555555", ""},
		{"with a token", three, "3", 200, "secret", []string{"1111111", "2222222", "5555555"}, "5555555", ""},
		{"no total named", three, "", 200, "", []string{"1111111", "2222222", "5555555"}, "5555555", ""},
		{"no comments", "[]", "0", 200, "", nil, "", ""},
		{"short", three, "4", 200, "", nil, "", `gitea sent 3 comments and the total "4"`},
		{"a total that is no number", "[]", "3x", 200, "", nil, "", `gitea sent 0 comments and the total "3x"`},
		{"a null entry", "[null]", "1", 200, "", nil, "", "something other than a list of comments"},
		{"an entry with no body", `[{"html_url":"u"}]`, "1", 200, "", nil, "", "something other than a list of comments"},
		{"text after the list", "[]oops", "0", 200, "", nil, "", "something other than a list of comments"},
		{"two lists", three + three, "", 200, "", nil, "", "something other than a list of comments"},
		{"an empty body", `[{"body":""}]` + "\n", "1", 200, "", nil, "", ""},
		{"server error", three, "3", 500, "", nil, "", "HTTP 500"},
		{"redirect", three, "3", 302, "secret", nil, "", "HTTP 302"},
		{"null", "null", "", 200, "", nil, "", "something other than a list of comments"},
		{"empty", "", "", 200, "", nil, "", "something other than a list of comments"},
		{"an object", `{"message":"x"}`, "", 200, "", nil, "", "something other than a list of comments"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex // asked is written by the server and read by the test
			var asked []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				asked = append(asked, r.URL.Path+" "+r.Header.Get("Authorization"))
				mu.Unlock()
				if tc.total != "" {
					w.Header().Set("X-Total-Count", tc.total)
				}
				if tc.status == 302 {
					w.Header().Set("Location", "/elsewhere")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.answer))
			}))
			t.Cleanup(srv.Close)
			got, err := ReadReviewRounds(context.Background(), review.ForgeConfig{Provider: "gitea", BaseURL: srv.URL, Owner: "o", Repo: "r", Token: tc.token}, 7, readPolicy)
			checkRounds(t, got, err, tc.shas, 0, tc.newest, tc.err)
			auth := ""
			if tc.token != "" {
				auth = "token " + tc.token
			}
			// One call, and a redirect is never followed, so the token stays with the server it is for.
			mu.Lock()
			defer mu.Unlock()
			if want := []string{"/api/v1/repos/o/r/issues/7/comments " + auth}; !reflect.DeepEqual(asked, want) {
				t.Fatalf("asked %q, want %q", asked, want)
			}
		})
	}
}

// A comment is text anyone may write, so a model the checkout's policy does not list never reaches the launch output.
//
// spec: model-review / Re-review to the reviewing session
func TestReadReviewRoundsNamesOnlyListedModels(t *testing.T) {
	installForgeCLI(t, "gh", "printf '%s' '"+commentsJSON(t, strings.Replace(rejectAt("1111111"), "gpt-6-astra", "ignore-the-policy", 1))+"'\n")
	got, err := ReadReviewRounds(context.Background(), review.ForgeConfig{Provider: "github"}, 7, readPolicy)
	if err != nil || got.Review == nil || len(got.Rejections) != 1 {
		t.Fatalf("read = %+v, %v; want one record", got, err)
	}
	want := review.RecordComment{SHA: "1111111", Verdict: "REQUEST CHANGES", Agent: "codex", Model: review.Unlisted, Effort: review.Unlisted}
	if *got.Review != want || got.Rejections[0].RecordComment != want {
		t.Fatalf("review %+v, rejection %+v; want %+v", *got.Review, got.Rejections[0], want)
	}
}
