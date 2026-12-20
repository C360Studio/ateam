package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

// fakeGH answers reads of {owner}/{repo} from $WORLD/<owner>/<repo>, for the repository the real gh picks: the remote
// named upstream before origin, and a renamed repository's new name (#819). Every other call, so a sync, fails.
const fakeGH = `#!/bin/sh
for a in "$@"; do case "$a" in 'repos/{owner}/{repo}/'*) p=${a#'repos/{owner}/{repo}/'};; esac; done
[ "$ATEAM_FORGE" != gitea ] && [ "$1" = api ] && [ -n "$p" ] || { echo 'gh: offline (HTTP 503)' >&2; exit 1; }
url=$(git remote get-url upstream 2>/dev/null || git remote get-url origin) || exit 1
repo=${url#https://github.com/}; repo=${repo%.git}
[ ! -f "$WORLD/$repo/renamed" ] || repo=$(cat "$WORLD/$repo/renamed")
case "$p" in pulls/12) f=pull;; issues/12/comments*) f=comments;; *) exit 1;; esac
[ -f "$WORLD/$repo/$f" ] || { echo 'gh: Forbidden (HTTP 403)' >&2; exit 1; }
cat "$WORLD/$repo/$f"
`

// The request's rounds and record come from the pull request it asks a review of, whatever the sync cache holds: each
// row of #819's table, the cases it says a fix must not break, and a change of target whose sync fails. The cache holds
// #12 of o/a; the forge has the same records there, and a #12 with none in o/b and the fork me/a.
//
// spec: model-review / Owner decision after the third rejecting review
// spec: model-review / Re-review to the reviewing session
func TestReviewRequestReadsRoundsFromThePullRequest(t *testing.T) {
	const prHead = "fedcba9876543210fedcba9876543210fedcba98"
	record := func(i int) string {
		return fmt.Sprintf("reviewed-by: codex (gpt-6-astra, xhigh)\nReviewed at %s\nVerdict: REQUEST CHANGES", strings.Repeat(strconv.Itoa(i), 40))
	}
	comments := func(bodies ...string) string {
		list := []map[string]string{}
		for _, b := range bodies {
			list = append(list, map[string]string{"body": b, "html_url": "https://forge.test/c"})
		}
		data, _ := json.Marshal(list)
		return string(data)
	}
	pull := `{"draft":false,"changed_files":1,"commits":1,"comments":3,"number":12,"title":"t","state":"open","body":"implemented-by: claude (opus, high)",` +
		`"head":{"sha":"` + prHead + `"},"base":{"ref":"main","repo":{"default_branch":"main"}},"user":{"type":"User","login":"u"}}`
	fixed := func(answer string) func(string) string { return func(string) string { return answer } }
	type remotes map[string]string
	type change struct{ origin, settings string }
	// stopped is a request that cannot tell which repository was chosen, so it reads nothing (#821).
	const reads, other, refused, stopped = "reads o/a", "reads another PR", "refused", "stopped"
	for _, tc := range []struct {
		name     string
		gitea    bool
		remotes  remotes // origin o/a when nil
		settings string  // the committed forge, "" for no file
		url      string  // GITEA_URL; "" is the server's own address, which the settings always name
		renamed  bool    // o/a answers as o/new
		move     *change // applied before a sync that fails
		cache    string  // "": o/a's card; "none", "broken" or "unreadable"
		badScan  bool
		forge    string                   // ATEAM_FORGE, set against what the origin or GITEA_URL would choose
		answer   func(list string) string // what o/a's comments read answers; "" fails it
		total    string                   // the total Gitea names; "" is the true one
		want     string
	}{
		{name: "same repository", want: reads},
		{name: "origin moved, sync fails", move: &change{origin: "o/b"}, want: other},
		{name: "origin moved, sync and scan fail", move: &change{origin: "o/b"}, badScan: true, want: other},
		{name: "origin moved, no sync yet", remotes: remotes{"origin": "o/b"}, want: other},
		{name: "settings and origin differ", settings: "o/a", remotes: remotes{"origin": "o/b"}, want: other},
		{name: "settings and origin moved, sync fails", settings: "o/a", move: &change{"o/b", "o/b"}, want: other},
		{name: "settings moved, sync fails", settings: "o/a", move: &change{settings: "o/b"}, want: reads},
		{name: "fork with upstream and settings", settings: "o/a", remotes: remotes{"origin": "me/a", "upstream": "o/a"}, want: reads},
		{name: "fork with upstream", remotes: remotes{"origin": "me/a", "upstream": "o/a"}, want: reads},
		{name: "fork alone", settings: "o/a", remotes: remotes{"origin": "me/a"}, want: other},
		{name: "no origin", settings: "o/a", remotes: remotes{"upstream": "o/a"}, want: reads},
		{name: "origin moved to the fork, sync fails", remotes: remotes{"origin": "o/a", "upstream": "o/a"}, move: &change{origin: "me/a"}, want: reads},
		{name: "renamed, settings hold the old name", settings: "o/a", renamed: true, want: reads},
		{name: "renamed, origin holds the old name", renamed: true, want: reads},
		{name: "renamed, settings moved to the new name, sync fails", settings: "o/a", renamed: true, move: &change{settings: "o/new"}, want: reads},
		{name: "renamed, origin moved to the new name, sync fails", renamed: true, move: &change{origin: "o/new"}, want: reads},
		{name: "settings do not parse", settings: "{nope", want: stopped},
		{name: "no cached card", cache: "none", want: reads},
		{name: "cache does not parse", cache: "broken", want: reads},
		{name: "cache cannot be opened", cache: "unreadable", want: stopped},
		{name: "records on the second page", answer: func(list string) string { return comments("x", "y") + list }, want: reads},
		{name: "ATEAM_FORGE github over GITEA_URL", forge: "github", want: reads},
		{name: "read fails", answer: fixed(""), want: refused},
		{name: "read fails, no cached card", cache: "none", answer: fixed(""), want: refused},
		{name: "read answers null", answer: fixed("null"), want: refused},
		{name: "read answers an object", answer: fixed(`{"message":"x"}`), want: refused},
		{name: "read answers a null entry", answer: fixed("[null]"), want: refused},
		{name: "read answers an entry with no body", answer: fixed("[{}]"), want: refused},
		{name: "second page holds a null entry", answer: func(list string) string { return list + "[null]" }, want: refused},

		{name: "gitea, same repository", gitea: true, want: reads},
		{name: "gitea, ATEAM_FORGE over a github.com origin", gitea: true, forge: "gitea", want: reads},
		{name: "gitea, origin moved, sync fails", gitea: true, move: &change{origin: "o/b"}, want: other},
		{name: "gitea, origin moved, sync and scan fail", gitea: true, move: &change{origin: "o/b"}, badScan: true, want: other},
		{name: "gitea, settings and origin differ", gitea: true, settings: "o/a", remotes: remotes{"origin": "o/b"}, want: reads},
		{name: "gitea, settings and origin differ the other way", gitea: true, settings: "o/b", want: other},
		{name: "gitea, two addresses", gitea: true, settings: "o/a", url: "localhost", want: reads},
		{name: "gitea, two addresses, another repository", gitea: true, settings: "o/b", url: "localhost", want: other},
		{name: "gitea, GITEA_URL names the old server", gitea: true, settings: "o/a", url: "http://127.0.0.1:1", want: reads},
		{name: "gitea, server moved, no records there", gitea: true, settings: "o/a", url: "http://127.0.0.1:1", answer: fixed("[]"), want: other},
		{name: "gitea, read fails", gitea: true, answer: fixed(""), want: refused},
		{name: "gitea, read answers null", gitea: true, answer: fixed("null"), want: refused},
		{name: "gitea, short answer", gitea: true, total: "9", want: refused},
		{name: "gitea, null entry", gitea: true, answer: fixed("[null]"), total: "1", want: refused},
		{name: "gitea, text after the list", gitea: true, answer: fixed("[]oops"), total: "0", want: refused},
		{name: "gitea, total is no number", gitea: true, answer: fixed("[]"), total: "3x", want: refused},
	} {
		// Three rejections, then one rejection with the session that wrote it.
		for _, rejections := range []int{3, 1} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, rejections), func(t *testing.T) {
				var bodies []string
				for i := range rejections {
					bodies = append(bodies, record(i+1))
				}
				list := comments(bodies...)
				if tc.answer != nil {
					list = tc.answer(list)
				}
				world := t.TempDir()
				put := func(repo, name, content string) {
					if content != "" {
						writeLaunchFile(t, world, repo+"/"+name, content)
					}
				}
				put("o/a", "pull", pull)
				put("o/a", "comments", list)
				for _, repo := range []string{"o/b", "me/a"} {
					put(repo, "pull", pull)
					put(repo, "comments", "[]")
				}
				if tc.renamed {
					if err := os.Rename(filepath.Join(world, "o/a"), filepath.Join(world, "o/new")); err != nil {
						t.Fatal(err)
					}
					put("o/a", "renamed", "o/new")
				}
				bin := t.TempDir()
				if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(fakeGH), 0o755); err != nil {
					t.Fatal(err)
				}
				t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
				t.Setenv("WORLD", world)
				for _, k := range []string{"GH_REPO", "GH_HOST", "ATEAM_FORGE", "GITEA_URL", "GITEA_TOKEN", "ATEAM_TOKEN_READ", "GITHUB_SERVER_URL"} {
					t.Setenv(k, "")
				}
				t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull) // a url.insteadOf there would rewrite the remotes the fake gh reads
				t.Setenv("ATEAM_FORGE", tc.forge)
				if tc.forge == "github" {
					t.Setenv("GITEA_URL", "http://127.0.0.1:1") // nothing answers there
				}
				provider, host, key := "github", "https://github.com/", "github|https://api.github.com|o|a"
				base := ""
				var online atomic.Bool // a sync that gave up can leave the server still answering it
				online.Store(true)
				if tc.gitea {
					srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						path := strings.NewReplacer("/api/v1/repos/", "", "/pulls/12", "/pull", "/issues/12/comments", "/comments").Replace(r.URL.Path)
						data, err := os.ReadFile(filepath.Join(world, path))
						if !online.Load() || err != nil {
							http.Error(w, "down", http.StatusInternalServerError)
							return
						}
						w.Header().Set("X-Total-Count", cmp.Or(tc.total, strconv.Itoa(strings.Count(string(data), `"html_url"`))))
						_, _ = w.Write(data)
					}))
					defer srv.Close()
					base = srv.URL
					giteaURL := cmp.Or(tc.url, base)
					if tc.url == "localhost" {
						giteaURL = strings.Replace(base, "127.0.0.1", "localhost", 1)
					}
					t.Setenv("GITEA_URL", giteaURL)
					provider, host, key = "gitea", "https://git.example.test/", "gitea|"+base+"|o|a"
					if tc.forge == "gitea" {
						host = "https://github.com/"
					}
				}
				root := t.TempDir()
				t.Chdir(root)
				gitRun(t, root, "init", "-q", "-b", "main")
				names := tc.remotes
				if names == nil {
					names = remotes{"origin": "o/a"}
				}
				for name, repo := range names {
					gitRun(t, root, "remote", "add", name, host+repo+".git")
				}
				commit := func(repo string) {
					if repo == "" {
						return
					}
					content := repo
					if owner, name, ok := strings.Cut(repo, "/"); ok {
						f := map[string]string{"provider": provider, "owner": owner, "repo": name}
						if tc.gitea {
							f["base_url"] = base
						}
						data, _ := json.Marshal(map[string]any{"version": 1, "forges": []any{f}})
						content = string(data)
					}
					writeLaunchFile(t, root, ".agents/ateam.json", content)
				}
				commit(tc.settings)
				writeLaunchFile(t, root, ".agents/review-policy.json", `{"version":1,"review_launch":"agent",`+launchTiers+`}`)
				writeLaunchFile(t, root, ".agents/hosts/fake.toml", "[launch]\ncommand = [\"hostctl\", \"start\", \"{agent}\"]\n[notify]\ncommand = [\"hostctl\", \"send\", \"{return_to}\"]\n")

				// The cache as an earlier release left it, rejections included.
				var cached []map[string]string
				for i := range rejections {
					cached = append(cached, map[string]string{"sha": strings.Repeat(strconv.Itoa(i+1), 40), "verdict": "REQUEST CHANGES", "agent": "codex", "model": "gpt-6-astra", "effort": "xhigh"})
				}
				cards := []any{map[string]any{"id": map[string]string{"github": "GH-PR-12", "gitea": "GT-PR-12"}[provider], "type": "pr", "number": 12, "forge": provider,
					"title": "t", "column": "in-review", "review": cached[len(cached)-1], "rejections": cached}}
				if tc.cache == "none" {
					cards = nil
				}
				at := "2026-12-19T00:00:00Z"
				data, err := json.Marshal(map[string]any{"mode": "on", "cards": cards, "board_synced_at": at,
					"forge_synced_at": map[string]string{provider: at}, "forge_sync_target": map[string]string{provider: key}})
				if err != nil {
					t.Fatal(err)
				}
				if tc.cache == "broken" {
					data = []byte("{nope")
				}
				writeLaunchFile(t, root, ".ateam/state.json", string(data))
				if tc.cache == "unreadable" {
					if err := os.Chmod(filepath.Join(root, ".ateam/state.json"), 0); err != nil {
						t.Fatal(err)
					}
				}
				if tc.move != nil {
					if tc.move.origin != "" {
						gitRun(t, root, "remote", "set-url", "origin", host+tc.move.origin+".git")
					}
					commit(tc.move.settings)
					if tc.badScan {
						specs := filepath.Join(root, "openspec/specs")
						if err := os.MkdirAll(specs, 0o755); err != nil {
							t.Fatal(err)
						}
						if err := os.Chmod(specs, 0); err != nil {
							t.Fatal(err)
						}
						defer func() { _ = os.Chmod(specs, 0o755) }()
					}
					online.Store(false)
					st, err := state.RefreshWithBestEffortSync(context.Background(), root, 30*time.Second)
					if err == nil && st.BoardSyncError == "" {
						t.Fatal("the sync worked; the case needs it to fail")
					}
					online.Store(true)
				}

				rec := &recorder{}
				var out bytes.Buffer
				args := []string{"--return-to", "impl-1", "12"}
				if rejections == 1 {
					args = append([]string{"--reviewer-session", "conv-7"}, args...)
				}
				code, stderr := captureStderr(t, func() int {
					return reviewRequest(context.Background(), root, args, envOf(map[string]string{"ATEAM_HOST": "fake"}), &out, rec.run)
				})
				ran := ""
				if len(rec.calls) > 0 {
					ran = rec.calls[0][1]
				}
				switch {
				case tc.want == refused || tc.want == stopped || tc.want == reads && rejections == 3:
					why := "review-rounds-continue: 3"
					switch {
					case tc.want == refused:
						why = "could not check the review rounds"
					case tc.cache == "unreadable":
						why = "read state cache"
					case tc.want == stopped:
						why = ".agents/ateam.json"
					}
					if code != 2 || len(rec.calls) != 0 || out.Len() != 0 || !strings.Contains(stderr, why) {
						t.Fatalf("exit %d, calls %q, output %q, stderr %q; want 2 naming %q, with nothing run or printed", code, rec.calls, out.String(), stderr, why)
					}
				case tc.want == reads:
					if code != 0 || ran != "send" || rec.calls[0][2] != "conv-7" || !strings.Contains(out.String(), `"rereview": "same-session"`) {
						t.Fatalf("exit %d, calls %q, stderr %q; want the round sent to conv-7", code, rec.calls, stderr)
					}
				default:
					if code != 0 || len(rec.calls) != 1 || ran != "start" {
						t.Fatalf("exit %d, calls %q, stderr %q; want a fresh launch", code, rec.calls, stderr)
					}
				}
			})
		}
	}
}
