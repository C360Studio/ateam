package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

var forgeEnv = []string{"ATEAM_FORGE", "GITEA_URL", "ATEAM_TOKEN_READ", "ATEAM_TOKEN_WRITE", "GITEA_TOKEN", "ATEAM_GITEA_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"}

// requestLog keeps what each request a server got said; handlers run on other goroutines than the test.
type requestLog struct {
	mu   sync.Mutex
	seen []string
}

func (l *requestLog) add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seen = append(l.seen, s)
}

func (l *requestLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.seen)
}

// authServer is a fake server that logs the path and Authorization header of every request it gets.
func authServer(t *testing.T, h http.HandlerFunc) (url string, log *requestLog) {
	t.Helper()
	log = &requestLog{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.add(r.URL.Path + " " + r.Header.Get("Authorization"))
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, log
}

// giteaWithHead answers as a Gitea whose every repository holds pull request 12, at head, with no comments.
func giteaWithHead(head string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/issues/12/comments"):
			fmt.Fprint(w, "[]")
		case strings.HasSuffix(r.URL.Path, "/pulls/12"):
			fmt.Fprintf(w, `{"draft":false,"changed_files":1,"commits":1,"comments":0,"body":"implemented-by: claude (opus, high)","head":{"sha":%q},`+
				`"base":{"ref":"main","repo":{"default_branch":"main"}},"user":{"type":"User"}}`, head)
		default:
			http.NotFound(w, r)
		}
	}
}

// Both reads of a review request on a private Gitea repository, the pull request and its comments, send the read token,
// in the merge check's order, to the resolved address and nowhere else, and show it in nothing it prints, launches or
// stores (#821). The wrong behaviors this
// catches are an anonymous read, which such a server answers 404, a token sent on to a redirect's target or to
// origin's host when GITEA_URL names another, and a token in an error, the launch spec or the state file.
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
// spec: openspec/specs/model-review/spec.md#Requirement: Review request spec
func TestReviewRequestGiteaToken(t *testing.T) {
	const pull, comments = "/api/v1/repos/o/a/pulls/12 ", "/api/v1/repos/o/a/issues/12/comments "
	giteaPull := giteaWithHead("fedcba9876543210")
	private := func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			http.NotFound(w, r)
			return
		}
		giteaPull(w, r)
	}
	redirectComments := func(to string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/comments") {
				http.Redirect(w, r, to+r.URL.Path, http.StatusFound)
				return
			}
			giteaPull(w, r)
		}
	}
	refuse := func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }
	all := map[string]string{"ATEAM_TOKEN_READ": "sekret-read", "ATEAM_TOKEN_WRITE": "sekret-write", "GITEA_TOKEN": "sekret-gitea", "ATEAM_GITEA_TOKEN": "sekret-alt"}
	without := func(names ...string) map[string]string {
		env := map[string]string{}
		for k, v := range all {
			if !slices.Contains(names, k) {
				env[k] = v
			}
		}
		return env
	}
	for _, tc := range []struct {
		name     string
		env      map[string]string
		forge    http.HandlerFunc
		redirect string   // the read sent on to another address: "pull" or "comments"
		sent     []string // the requests the forge gets
		code     int
		says     string
	}{
		{name: "read role first", env: all, forge: private, sent: []string{pull + "token sekret-read", comments + "token sekret-read"}},
		{name: "then write role", env: without("ATEAM_TOKEN_READ"), forge: private, sent: []string{pull + "token sekret-write", comments + "token sekret-write"}},
		{name: "then GITEA_TOKEN", env: without("ATEAM_TOKEN_READ", "ATEAM_TOKEN_WRITE"), forge: private, sent: []string{pull + "token sekret-gitea", comments + "token sekret-gitea"}},
		{name: "then ATEAM_GITEA_TOKEN", env: without("ATEAM_TOKEN_READ", "ATEAM_TOKEN_WRITE", "GITEA_TOKEN"), forge: private, sent: []string{pull + "token sekret-alt", comments + "token sekret-alt"}},
		{name: "public repository without a token", forge: giteaPull, sent: []string{pull, comments}},
		{name: "a GitHub token is not sent", env: map[string]string{"GH_TOKEN": "sekret-gh", "GITHUB_TOKEN": "sekret-gh2"}, forge: giteaPull, sent: []string{pull, comments}},
		{name: "refused", env: all, forge: refuse, sent: []string{pull + "token sekret-read"}, code: 2, says: "HTTP 404"},
		{name: "redirect not followed", env: all, redirect: "pull", sent: []string{pull + "token sekret-read"}, code: 2, says: "HTTP 302"},
		{name: "redirect of the comments not followed", env: all, redirect: "comments", sent: []string{pull + "token sekret-read", comments + "token sekret-read"}, code: 2, says: "HTTP 302"},
		// A line break inside the value cannot be a header; net/http's error must not show it.
		{name: "unusable token", env: map[string]string{"GITEA_TOKEN": "sekret-a\nsekret-b"}, forge: private, code: 2, says: "Authorization"},
	} {
		for _, args := range [][]string{{"12"}, {"--implementer", "claude:opus:high", "12"}} {
			t.Run(fmt.Sprintf("%s/%d args", tc.name, len(args)), func(t *testing.T) {
				for _, k := range forgeEnv {
					t.Setenv(k, tc.env[k])
				}
				// elsewhere is both origin's host and the redirect's target. It would answer, so a wrong request succeeds.
				elsewhere, strays := authServer(t, giteaPull)
				answer := tc.forge
				switch tc.redirect {
				case "pull":
					answer = func(w http.ResponseWriter, r *http.Request) {
						http.Redirect(w, r, elsewhere+r.URL.Path, http.StatusFound)
					}
				case "comments":
					answer = redirectComments(elsewhere)
				}
				forge, seen := authServer(t, answer)
				t.Setenv("GITEA_URL", forge)
				root := t.TempDir()
				gitRun(t, root, "init", "-q")
				gitRun(t, root, "remote", "add", "origin", elsewhere+"/o/a.git")
				writeLaunchFile(t, root, ".agents/review-policy.json", `{"version":1,"review_launch":"agent",`+launchTiers+`}`)
				writeLaunchFile(t, root, ".agents/hosts/fake.toml", "[launch]\ncommand = [\"hostctl\", \"{sha}\", \"{prompt}\"]\n")

				ctx := context.Background()
				if len(tc.sent) == 0 {
					// The read takes an unsendable request for a fault and retries for a minute; end its first wait.
					var cancel context.CancelFunc
					ctx, cancel = context.WithTimeout(ctx, 2*time.Second)
					defer cancel()
				}
				var out bytes.Buffer
				var rec recorder
				code, stderr := captureStderr(t, func() int {
					return reviewRequest(ctx, root, args, envOf(map[string]string{"ATEAM_HOST": "fake"}), &out, rec.run)
				})
				if code != tc.code || !strings.Contains(stderr, tc.says) {
					t.Fatalf("exit %d, stderr %q; want %d naming %q", code, stderr, tc.code, tc.says)
				}
				if launched := len(rec.calls) == 1 && strings.Contains(out.String(), `"head_sha": "fedcba9876543210"`); launched != (code == 0) {
					t.Fatalf("launched = %v at exit %d\ncalls %q\nout %s", launched, code, rec.calls, out.String())
				}
				if got := seen.all(); !slices.Equal(got, tc.sent) {
					t.Fatalf("the forge got %q; want %q", got, tc.sent)
				}
				if got := strays.all(); len(got) != 0 {
					t.Fatalf("another address got %q", got)
				}
				shown := out.String() + stderr + fmt.Sprint(rec.calls)
				if err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return err
					}
					b, err := os.ReadFile(p)
					shown += string(b)
					return err
				}); err != nil {
					t.Fatal(err)
				}
				if code == 0 && !strings.Contains(shown, `"review_requests"`) {
					t.Fatal("the launched request was not stored, so the state file was not searched")
				}
				if strings.Contains(shown, "sekret") {
					t.Fatalf("a token is shown:\n%s", shown)
				}
			})
		}
	}
}

// targetLog stands in for the network: every address is a Gitea whose every repository holds pull request 12 at a head
// of its own, so a right answer from a wrong repository shows. It keeps each request, also one to a host no test server
// can own, such as github.com.
type targetLog struct{ requestLog }

func (l *targetLog) RoundTrip(r *http.Request) (*http.Response, error) {
	l.add(r.URL.Scheme + "://" + r.URL.Host + r.URL.Path + " " + r.Header.Get("Authorization"))
	target, _, _ := strings.Cut(r.URL.Host+r.URL.Path, "/api/v1/")
	_, rest, _ := strings.Cut(r.URL.Path, "/api/v1/repos/")
	repo := strings.Join(strings.SplitN(rest, "/", 3)[:2], "/")
	w := httptest.NewRecorder()
	giteaWithHead(targetHead(target+" "+repo))(w, r)
	return w.Result(), nil
}

func targetHead(target string) string { return fmt.Sprintf("%x", sha1.Sum([]byte(target))) }

// ghOnGitHub is gh as the request sees it: it logs its arguments and knows only a github.com origin, where #12 has the
// head 00...0.
const ghOnGitHub = `#!/bin/sh
echo "$*" >> "$GH_CALLS"
case "$(git remote get-url origin)" in https://github.com/*) ;; *) echo 'gh: no GitHub remote (HTTP 404)' >&2; exit 1;; esac
case "$*" in
*comments*) echo '[]';;
*) echo '{"draft":false,"changed_files":1,"commits":1,"body":"implemented-by: claude (opus, high)","head":{"sha":"0000000000000000000000000000000000000000"},"base":{"ref":"main","repo":{"default_branch":"main"}},"user":{"type":"User"}}';;
esac
`

// Both reads go to the repository the shared selection names, address, owner and repository together, and the token with
// them: the committed forge list's, else the saved one's, else the detected one (#821). The wrong behaviors this catches
// are a list that only permits a token for the repository origin names, a token or an anonymous read to any other
// address, github.com however it is spelled included, and a request that goes on when the choice cannot be read.
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
// spec: openspec/specs/model-review/spec.md#Requirement: Review request spec
// spec: openspec/specs/model-review/spec.md#Requirement: Owner decision after the third rejecting review
func TestReviewRequestForgeChoice(t *testing.T) {
	const (
		giteaOrigin  = "https://gitea.example.test/o/b.git"
		plainOrigin  = "https://git.example.test/o/b.git"
		githubOrigin = "https://github.com/o/b.git"
		server       = "https://forge.example.test"
		listed       = "https://listed.example.test"
		onGitHub     = `{"provider":"github","owner":"o","repo":"a"}`
		github       = "gh"
		gitHubs      = "the Gitea address is GitHub's"
	)
	gitea := func(base, owner, repo string) string {
		return fmt.Sprintf(`{"provider":"gitea","base_url":%q,"owner":%q,"repo":%q}`, base, owner, repo)
	}
	list := func(forges ...string) string { return `{"version":1,"forges":[` + strings.Join(forges, ",") + `]}` }
	// What an earlier release's board saved; the first entry is the active one.
	saved := func(forges ...string) string {
		return `{"forges_configured":true,"forge":` + forges[0] + `,"forges":[` + strings.Join(forges, ",") + `]}`
	}
	// The copy a committed list left, over the saved list it shadowed.
	restored := func(copied, board string) string {
		return `{"forges_configured":true,"forges_from_settings":true,"forge":` + copied + `,"forges":[` + copied + `],"board_forges":{"forge":` + board + `,"forges":[` + board + `]}}`
	}
	choice, other := gitea(listed, "o", "a"), gitea("https://other.example.test", "o", "a")
	for _, tc := range []struct {
		name, origin, forge, giteaURL string
		settings, saved               string // .agents/ateam.json and .ateam/state.json
		read                          string // address, space, repository of the one target read, github, or "" for no request
		says                          string // in stderr
	}{
		// A list, against an origin or a GITEA_URL that names something else.
		{name: "committed, another host", origin: plainOrigin, settings: list(choice), read: listed + " o/a"},
		{name: "committed, another repository on the server", origin: giteaOrigin, settings: list(gitea("https://gitea.example.test", "o", "a")), read: "https://gitea.example.test o/a"},
		{name: "committed, another owner on the server", origin: giteaOrigin, settings: list(gitea("https://gitea.example.test", "p", "b")), read: "https://gitea.example.test p/b"},
		{name: "committed, another port and base path", origin: giteaOrigin, settings: list(gitea("https://gitea.example.test:8443/git", "o", "b")), read: "https://gitea.example.test:8443/git o/b"},
		{name: "committed, against GITEA_URL", origin: giteaOrigin, giteaURL: server, settings: list(choice), read: listed + " o/a"},
		{name: "committed, against a github.com origin", origin: githubOrigin, settings: list(choice), read: listed + " o/a"},
		{name: "committed over saved", origin: giteaOrigin, settings: list(choice), saved: saved(other), read: listed + " o/a"},
		{name: "saved, another host", origin: plainOrigin, saved: saved(choice), read: listed + " o/a"},
		{name: "saved, against GITEA_URL", origin: giteaOrigin, giteaURL: server, saved: saved(choice), read: listed + " o/a"},
		{name: "saved, settings without a list", origin: giteaOrigin, settings: `{"version":1}`, saved: saved(choice), read: listed + " o/a"},
		{name: "restored after a committed list is gone", origin: giteaOrigin, saved: restored(other, choice), read: listed + " o/a"},
		{name: "both providers, a gitea origin", origin: giteaOrigin, settings: list(onGitHub, choice), read: listed + " o/a"},
		{name: "both providers, a github.com origin", origin: githubOrigin, settings: list(choice, onGitHub), read: github},
		// ATEAM_FORGE only picks among the listed.
		{name: "github over a list naming only a gitea", origin: giteaOrigin, forge: "github", settings: list(choice), read: listed + " o/a"},
		{name: "github over both providers", origin: githubOrigin, forge: "github", giteaURL: server, settings: list(choice, onGitHub), read: github},
		{name: "gitea over both providers", origin: githubOrigin, forge: "gitea", settings: list(onGitHub, choice), read: listed + " o/a"},
		// No list: what detection resolves.
		{name: "a gitea origin", origin: giteaOrigin, read: "https://gitea.example.test o/b"},
		{name: "a plain origin", origin: plainOrigin, read: "https://git.example.test o/b"},
		{name: "GITEA_URL with origin's repository", origin: giteaOrigin, giteaURL: server, read: server + " o/b"},
		{name: "an internationalized host", origin: giteaOrigin, giteaURL: "https://b\u00fccher.example.test", read: "https://b\u00fccher.example.test o/b"},
		{name: "a copy of a removed committed list", origin: giteaOrigin, saved: `{"forges_configured":true,"forges_from_settings":true,"forge":` + other + `,"forges":[` + other + `]}`, read: "https://gitea.example.test o/b"},
		{name: "only remembered from a sync", origin: giteaOrigin, saved: `{"forge":` + other + `,"forges":[` + other + `]}`, read: "https://gitea.example.test o/b"},
		{name: "a damaged state file", origin: giteaOrigin, saved: strings.Replace(saved(choice), "{", `{"cards":"invalid",`, 1), read: "https://gitea.example.test o/b", says: "its bytes are kept"},
		{name: "a github.com origin", origin: githubOrigin, read: github},
		{name: "a github.com origin, listed", origin: githubOrigin, settings: list(onGitHub), read: github},
		// Nothing is read.
		{name: "github over a gitea origin and GITEA_URL", origin: giteaOrigin, forge: "github", giteaURL: server, says: "no GitHub remote"},
		{name: "github over a gitea origin", origin: giteaOrigin, forge: "github", says: "no GitHub remote"},
		{name: "a list naming only github on a gitea checkout", origin: giteaOrigin, giteaURL: server, settings: list(onGitHub), says: "no GitHub remote"},
		{name: "invalid settings", origin: giteaOrigin, settings: "{", says: ".agents/ateam.json"},
		{name: "invalid settings over a saved list", origin: giteaOrigin, settings: "{", saved: saved(choice), says: ".agents/ateam.json"},
		{name: "a state file that cannot be opened", origin: giteaOrigin, saved: "a directory", says: "read state cache"},
		{name: "a listed http address", origin: giteaOrigin, settings: list(gitea("http://listed.example.test", "o", "a")), says: "requires HTTPS"},
		{name: "github.com with a final dot, origin", origin: "https://github.com./o/b.git", forge: "gitea", says: gitHubs},
		{name: "github.com with a full-width stop, origin", origin: "https://github.com\uff61/o/b.git", forge: "gitea", says: gitHubs},
		{name: "github.com with an ideographic stop, GITEA_URL", origin: giteaOrigin, giteaURL: "https://github\u3002com", says: gitHubs},
		{name: "a subdomain with a final dot and port, GITEA_URL", origin: giteaOrigin, giteaURL: "https://ssh.github.com.:443", says: gitHubs},
		{name: "a subdomain with a full-width dot, listed", origin: giteaOrigin, settings: list(gitea("https://ssh.github\uff0ecom", "o", "a")), says: gitHubs},
		{name: "github.com with an ideographic stop, saved", origin: giteaOrigin, saved: saved(gitea("https://github\u3002com", "o", "a")), says: gitHubs},
	} {
		for _, args := range [][]string{{"12"}, {"--implementer", "claude:opus:high", "12"}} {
			for _, token := range []string{"sekret-read", ""} {
				t.Run(fmt.Sprintf("%s/%d args/token %v", tc.name, len(args), token != ""), func(t *testing.T) {
					for _, k := range append([]string{"GH_REPO", "GH_HOST"}, forgeEnv...) {
						t.Setenv(k, "")
					}
					t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull) // a url.insteadOf there would rewrite origin
					t.Setenv("ATEAM_FORGE", tc.forge)
					t.Setenv("GITEA_URL", tc.giteaURL)
					t.Setenv("ATEAM_TOKEN_READ", token)
					bin := t.TempDir()
					if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(ghOnGitHub), 0o755); err != nil {
						t.Fatal(err)
					}
					ghCalls := filepath.Join(bin, "calls")
					t.Setenv("GH_CALLS", ghCalls)
					t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
					net := &targetLog{}
					prev := http.DefaultTransport
					http.DefaultTransport = net
					defer func() { http.DefaultTransport = prev }()
					root := t.TempDir()
					t.Chdir(root) // gh resolves the repository from the working directory
					gitRun(t, root, "init", "-q")
					gitRun(t, root, "remote", "add", "origin", tc.origin)
					writeLaunchFile(t, root, ".agents/review-policy.json", `{"version":1,"review_launch":"agent",`+launchTiers+`}`)
					if tc.settings != "" {
						writeLaunchFile(t, root, ".agents/ateam.json", tc.settings)
					}
					if tc.saved == "a directory" {
						writeLaunchFile(t, root, ".ateam/state.json/file", "")
					} else if tc.saved != "" {
						writeLaunchFile(t, root, ".ateam/state.json", tc.saved)
					}
					var out bytes.Buffer
					code, stderr := captureStderr(t, func() int {
						return reviewRequest(context.Background(), root, args, envOf(map[string]string{"ATEAM_HOST": "cli"}), &out, (&recorder{}).run)
					})

					var requests []string
					wantCode, head, forge, calls := 2, "", "", ""
					switch base, repo, ok := strings.Cut(tc.read, " "); {
					case ok:
						auth := ""
						if token != "" {
							auth = "token " + token
						}
						api := base + "/api/v1/repos/" + repo
						requests = []string{api + "/pulls/12 " + auth, api + "/issues/12/comments " + auth}
						_, host, _ := strings.Cut(base, "://")
						wantCode, head, forge = 0, targetHead(host+" "+repo), "gitea"
					case tc.read == github:
						wantCode, head, forge = 0, strings.Repeat("0", 40), "github"
						calls = "api repos/{owner}/{repo}/pulls/12\napi --paginate repos/{owner}/{repo}/issues/12/comments?per_page=100\n"
					case strings.Contains(tc.says, "no GitHub remote"):
						calls = "api repos/{owner}/{repo}/pulls/12\n"
					}
					if got := net.all(); !slices.Equal(got, requests) {
						t.Fatalf("requests %q, want %q", got, requests)
					}
					ran, err := os.ReadFile(ghCalls)
					if err != nil && !os.IsNotExist(err) {
						t.Fatal(err)
					}
					if string(ran) != calls {
						t.Fatalf("gh calls %q, want %q", ran, calls)
					}
					if code != wantCode || (out.Len() > 0) != (wantCode == 0) || !strings.Contains(out.String(), head) || !strings.Contains(stderr, tc.says) || (tc.says == "") != (stderr == "") {
						t.Fatalf("exit %d, out %q, stderr %q; want exit %d, head %q, stderr naming %q", code, out.String(), stderr, wantCode, head, tc.says)
					}
					if strings.Contains(out.String()+stderr, "sekret") {
						t.Fatalf("the token is shown: %s%s", out.String(), stderr)
					}
					if code != 0 {
						return
					}
					st, err := state.Load(root)
					if err != nil || len(st.ReviewRequests) != 1 || st.ReviewRequests[0].Forge != forge {
						t.Fatalf("stored requests %+v, err %v; want one on %s", st.ReviewRequests, err, forge)
					}
				})
			}
		}
	}
}

// A request settles its repository once: a choice replaced while the pull request is being served changes neither where
// the review rounds are read nor the provider that is stored. The wrong behavior this catches pairs o/a's head with
// o/b's comments, which skips the owner's decision after o/a's third rejection (PR #822 review round 4).
// spec: openspec/specs/model-review/spec.md#Requirement: Review request spec
// spec: openspec/specs/model-review/spec.md#Requirement: Owner decision after the third rejecting review
func TestReviewRequestChoosesItsForgeOnce(t *testing.T) {
	const head = "fedcba9876543210fedcba9876543210fedcba98"
	rejection := func(i int) string {
		return fmt.Sprintf(`{"body":"reviewed-by: codex (gpt-6-astra, xhigh)\nReviewed at %s\nVerdict: REQUEST CHANGES"}`, strings.Repeat(fmt.Sprint(i), 40))
	}
	put := func(root, name, content string) error { // in one step, as an editor or a sync replaces it
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p+".new", []byte(content), 0o600); err != nil {
			return err
		}
		return os.Rename(p+".new", p)
	}
	committed := func(root, forge string) error {
		return put(root, ".agents/ateam.json", `{"version":1,"forges":[`+forge+`]}`)
	}
	saved := func(root, forge string) error {
		return put(root, ".ateam/state.json", `{"forges_configured":true,"forge":`+forge+`,"forges":[`+forge+`]}`)
	}
	origin := func(root, forge string) error {
		repo := "a"
		if strings.Contains(forge, `"repo":"b"`) {
			repo = "b"
		}
		return exec.Command("git", "-C", root, "remote", "set-url", "origin", "https://gitea.example.test/o/"+repo+".git").Run()
	}
	for _, source := range []struct {
		name   string
		choose func(root, forge string) error
	}{{"committed list", committed}, {"saved list", saved}, {"origin", origin}} {
		for _, next := range []string{"another repository", "github"} {
			if source.name == "origin" && next == "github" {
				continue // GITEA_URL, which names the fake server, decides the provider
			}
			for _, args := range [][]string{{}, {"--implementer", "claude:opus:high"}, {"--dry-run"}, {"--reviewer-session", "conv-7"}, {"--reviewer-session", "conv-7", "--fresh"}} {
				for _, rejections := range []int{3, 1} {
					t.Run(fmt.Sprintf("%s to %s/%v/%d", source.name, next, args, rejections), func(t *testing.T) {
						for _, k := range forgeEnv {
							t.Setenv(k, "")
						}
						t.Setenv("ATEAM_TOKEN_READ", "sekret-read")
						root := t.TempDir()
						log := &requestLog{}
						var replaced atomic.Bool
						var url string // set before the request that starts the handler
						gitea := func(repo string) string {
							return fmt.Sprintf(`{"provider":"gitea","base_url":%q,"owner":"o","repo":%q}`, url, repo)
						}
						srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
							log.add(r.URL.Path + " " + r.Header.Get("Authorization"))
							if strings.HasSuffix(r.URL.Path, "/o/a/issues/12/comments") {
								var list []string
								for i := range rejections {
									list = append(list, rejection(i+1))
								}
								fmt.Fprint(w, "["+strings.Join(list, ",")+"]")
								return
							}
							if strings.HasSuffix(r.URL.Path, "/pulls/12") {
								to := gitea("b")
								if next == "github" {
									to = `{"provider":"github","base_url":"https://api.github.com","owner":"o","repo":"b"}`
								}
								if err := source.choose(root, to); err != nil {
									t.Errorf("replace the %s: %v", source.name, err)
								}
								replaced.Store(true)
							}
							giteaWithHead(head)(w, r)
						}))
						defer srv.Close()
						url = srv.URL
						t.Setenv("GITEA_URL", url)
						gitRun(t, root, "init", "-q")
						gitRun(t, root, "remote", "add", "origin", "https://gitea.example.test/o/a.git")
						if err := source.choose(root, gitea("a")); err != nil {
							t.Fatal(err)
						}
						writeLaunchFile(t, root, ".agents/review-policy.json", `{"version":1,"review_launch":"agent",`+launchTiers+`}`)
						writeLaunchFile(t, root, ".agents/hosts/fake.toml", "[launch]\ncommand = [\"hostctl\", \"start\", \"{agent}\"]\n[notify]\ncommand = [\"hostctl\", \"send\", \"{return_to}\"]\n")

						var out bytes.Buffer
						var rec recorder
						code, stderr := captureStderr(t, func() int {
							return reviewRequest(context.Background(), root, append(slices.Clone(args), "--return-to", "impl-1", "12"), envOf(map[string]string{"ATEAM_HOST": "fake"}), &out, rec.run)
						})
						if !replaced.Load() {
							t.Fatal("the choice was not replaced during the request")
						}
						want := []string{"/api/v1/repos/o/a/pulls/12 token sekret-read", "/api/v1/repos/o/a/issues/12/comments token sekret-read"}
						if got := log.all(); !slices.Equal(got, want) {
							t.Fatalf("requests %q, want %q", got, want)
						}
						st, err := state.Load(root)
						if err != nil {
							t.Fatal(err)
						}
						if rejections == 3 {
							if code != 2 || len(rec.calls) != 0 || out.Len() != 0 || len(st.ReviewRequests) != 0 || !strings.Contains(stderr, "review-rounds-continue: 3") {
								t.Fatalf("exit %d, calls %q, out %q, stored %+v, stderr %q; want the third-rejection stop", code, rec.calls, out.String(), st.ReviewRequests, stderr)
							}
							return
						}
						launched := 1
						if slices.Contains(args, "--dry-run") {
							launched = 0
						}
						if code != 0 || len(rec.calls) != launched || !strings.Contains(out.String(), head) || len(st.ReviewRequests) != launched {
							t.Fatalf("exit %d, calls %q, out %q, stored %+v, stderr %q; want %d launched and stored", code, rec.calls, out.String(), st.ReviewRequests, stderr, launched)
						}
						if launched == 1 && st.ReviewRequests[0].Forge != "gitea" {
							t.Fatalf("stored forge %q, want gitea, where the pull request was read", st.ReviewRequests[0].Forge)
						}
						if shown := fmt.Sprintf("%s%s%q%+v", out.String(), stderr, rec.calls, st.ReviewRequests); strings.Contains(shown, "sekret") {
							t.Fatalf("the token is shown: %s", shown)
						}
					})
				}
			}
		}
	}
}
