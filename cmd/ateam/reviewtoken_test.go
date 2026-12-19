package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var forgeEnv = []string{"ATEAM_FORGE", "GITEA_URL", "ATEAM_TOKEN_READ", "ATEAM_TOKEN_WRITE", "GITEA_TOKEN", "ATEAM_GITEA_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"}

// authLog is a fake server that keeps the Authorization header of every request it gets.
func authLog(t *testing.T, h http.HandlerFunc) (url string, seen *[]string) {
	t.Helper()
	seen = &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r.Header.Get("Authorization"))
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, seen
}

func giteaPull(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.URL.Path, "/api/v1/repos/") || !strings.HasSuffix(r.URL.Path, "/a/pulls/12") {
		http.NotFound(w, r)
		return
	}
	fmt.Fprint(w, `{"draft":false,"changed_files":1,"body":"implemented-by: claude (opus, high)","head":{"sha":"fedcba9876543210"},`+
		`"base":{"ref":"main","repo":{"default_branch":"main"}},"user":{"type":"User"}}`)
}

// A review request on a private Gitea repository sends the read token, in the merge check's order, to the resolved
// address and nowhere else, and shows it in nothing it prints, launches or stores (#821). The wrong behaviors this
// catches are an anonymous read, which such a server answers 404, a token sent on to a redirect's target or to
// origin's host when GITEA_URL names another, and a token in an error, the launch spec or the state file.
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
// spec: openspec/specs/model-review/spec.md#Requirement: Review request spec
func TestReviewRequestGiteaToken(t *testing.T) {
	private := func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			http.NotFound(w, r)
			return
		}
		giteaPull(w, r)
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
		redirect bool
		auth     string // the one Authorization value the forge gets
		sent     int    // requests the forge gets
		code     int
		says     string
	}{
		{name: "read role first", env: all, forge: private, auth: "token sekret-read", sent: 1},
		{name: "then write role", env: without("ATEAM_TOKEN_READ"), forge: private, auth: "token sekret-write", sent: 1},
		{name: "then GITEA_TOKEN", env: without("ATEAM_TOKEN_READ", "ATEAM_TOKEN_WRITE"), forge: private, auth: "token sekret-gitea", sent: 1},
		{name: "then ATEAM_GITEA_TOKEN", env: without("ATEAM_TOKEN_READ", "ATEAM_TOKEN_WRITE", "GITEA_TOKEN"), forge: private, auth: "token sekret-alt", sent: 1},
		{name: "public repository without a token", forge: giteaPull, sent: 1},
		{name: "a GitHub token is not sent", env: map[string]string{"GH_TOKEN": "sekret-gh", "GITHUB_TOKEN": "sekret-gh2"}, forge: giteaPull, sent: 1},
		{name: "refused", env: all, forge: refuse, auth: "token sekret-read", sent: 1, code: 2, says: "HTTP 404"},
		{name: "redirect not followed", env: all, redirect: true, auth: "token sekret-read", sent: 1, code: 2, says: "HTTP 302"},
		// A line break inside the value cannot be a header; net/http's error must not show it.
		{name: "unusable token", env: map[string]string{"GITEA_TOKEN": "sekret-a\nsekret-b"}, forge: private, code: 2, says: "Authorization"},
	} {
		for _, args := range [][]string{{"12"}, {"--implementer", "claude:opus:high", "12"}} {
			t.Run(fmt.Sprintf("%s/%d args", tc.name, len(args)), func(t *testing.T) {
				for _, k := range forgeEnv {
					t.Setenv(k, tc.env[k])
				}
				// elsewhere is both origin's host and the redirect's target. It would answer, so a wrong request succeeds.
				elsewhere, strays := authLog(t, giteaPull)
				if tc.redirect {
					tc.forge = func(w http.ResponseWriter, r *http.Request) {
						http.Redirect(w, r, elsewhere+r.URL.Path, http.StatusFound)
					}
				}
				forge, seen := authLog(t, tc.forge)
				t.Setenv("GITEA_URL", forge)
				root := t.TempDir()
				gitRun(t, root, "init", "-q")
				gitRun(t, root, "remote", "add", "origin", elsewhere+"/o/a.git")
				writeLaunchFile(t, root, ".agents/review-policy.json", `{"version":1,"review_launch":"agent",`+launchTiers+`}`)
				writeLaunchFile(t, root, ".agents/hosts/fake.toml", "[launch]\ncommand = [\"hostctl\", \"{sha}\", \"{prompt}\"]\n")

				ctx := context.Background()
				if tc.sent == 0 {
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
				if len(*seen) != tc.sent || slices.ContainsFunc(*seen, func(a string) bool { return a != tc.auth }) {
					t.Fatalf("the forge got Authorization %q; want %d of %q", *seen, tc.sent, tc.auth)
				}
				if len(*strays) != 0 {
					t.Fatalf("another address got %d requests, Authorization %q", len(*strays), *strays)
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

// The GitHub read stays gh's own: no token is resolved for it, even with one set (#821).
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestReviewRequestGitHubConfigHoldsNoToken(t *testing.T) {
	for _, k := range forgeEnv {
		t.Setenv(k, "")
	}
	t.Setenv("ATEAM_TOKEN_READ", "sekret-read")
	t.Setenv("GH_TOKEN", "sekret-gh")
	root := t.TempDir()
	gitRun(t, root, "init", "-q")
	gitRun(t, root, "remote", "add", "origin", "https://github.com/o/a.git")
	cfg, err := requestForgeConfig(context.Background(), root)
	if err != nil || cfg.Provider != "github" || cfg.Token != "" {
		t.Fatalf("provider %q, token set %v, err %v; want github and no token", cfg.Provider, cfg.Token != "", err)
	}
}

// hostLog stands in for the network: it answers every host as a Gitea holding pull request 12 and keeps each request's
// host and Authorization, so a request to a host no test server can own, such as github.com, is seen too.
type hostLog struct{ seen []string }

func (l *hostLog) RoundTrip(r *http.Request) (*http.Response, error) {
	l.seen = append(l.seen, r.URL.Host+" "+r.Header.Get("Authorization"))
	w := httptest.NewRecorder()
	giteaPull(w, r)
	return w.Result(), nil
}

// The token goes only to the Gitea address, owner and repository the user chose: the committed list, else the saved one,
// else GITEA_URL with origin's repository, else origin. A list that disagrees gets today's anonymous read and a warning;
// ATEAM_FORGE=github or an address at github.com gets no read at all. The wrong behaviors this catches are a token sent
// to a Gitea some list names only by provider, or to github.com written another way, and a refusal that stops a public
// repository or one server's second address, which work without a token (PR #822 review).
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
// spec: openspec/specs/model-review/spec.md#Requirement: Review request spec
func TestReviewRequestForgeChoice(t *testing.T) {
	const (
		giteaOrigin  = "https://gitea.example.test/o/a.git"
		plainOrigin  = "https://git.example.test/o/a.git"
		githubOrigin = "https://github.com/o/a.git"
		server       = "https://forge.example.test"
		onGitHub     = `{"provider":"github","owner":"o","repo":"a"}`
		differ       = " name different Gitea addresses or repositories"
		none         = " names no Gitea, but "
		committed    = ".agents/ateam.json"
		savedList    = "the forge list saved in .ateam/state.json"
	)
	gitea := func(base, repo string) string {
		return fmt.Sprintf(`{"provider":"gitea","base_url":%q,"owner":"o","repo":%q}`, base, repo)
	}
	list := func(forges string) string { return `{"version":1,"forges":[` + forges + `]}` }
	saved := func(forges string) string { return `{"forges_configured":true,"forges":[` + forges + `]}` }
	restored := func(copied, board string) string {
		return `{"forges_configured":true,"forges_from_settings":true,"forges":[` + copied + `],"board_forges":{"forges":[` + board + `]}}`
	}
	const other = "https://other.example.test"
	match, wrong := gitea("https://gitea.example.test", "a"), gitea(other, "a")
	for _, tc := range []struct {
		name, origin, forge, giteaURL string
		settings, saved               string // .agents/ateam.json and .ateam/state.json
		host                          string // the one host read, or "" when the request must be refused
		anonymous                     bool   // the read carries no token
		says                          string // in stderr; "" wants no stderr
	}{
		// ATEAM_FORGE=github, and github.com as a Gitea address however it is written: no read.
		{name: "github over a gitea host and GITEA_URL", origin: giteaOrigin, forge: "github", giteaURL: server, says: "ATEAM_FORGE is github"},
		{name: "github over a gitea host", origin: giteaOrigin, forge: "github", says: "ATEAM_FORGE is github"},
		{name: "github in other case and spaces", origin: giteaOrigin, forge: " GitHub ", says: "ATEAM_FORGE is github"},
		{name: "github over a matching list", origin: giteaOrigin, forge: "github", settings: list(match), says: "ATEAM_FORGE is github"},
		{name: "gitea over a github.com origin", origin: githubOrigin, forge: "gitea", says: "its address is github.com"},
		{name: "gitea over an ssh.github.com origin", origin: "ssh://git@ssh.github.com:443/o/a.git", forge: "gitea", says: "its address is github.com"},
		{name: "gitea over a dotted github.com origin", origin: "https://github.com./o/a.git", forge: "gitea", says: "its address is github.com"},
		{name: "gitea over a dotted github.com subdomain", origin: "https://ssh.github.com./o/a.git", forge: "gitea", says: "its address is github.com"},
		{name: "gitea over github.com with a port", origin: "https://github.com:8443/o/a.git", forge: "gitea", says: "its address is github.com"},
		{name: "GITEA_URL naming github.com", origin: githubOrigin, giteaURL: "https://GitHub.com", says: "its address is github.com"},
		{name: "GITEA_URL naming a dotted github.com", origin: giteaOrigin, giteaURL: "https://github.com.", says: "its address is github.com"},
		{name: "GITEA_URL naming a dotted subdomain and port", origin: giteaOrigin, giteaURL: "https://ssh.github.com.:443", says: "its address is github.com"},
		{name: "a list naming github.com as gitea", origin: githubOrigin, forge: "gitea", settings: list(gitea("https://github.com", "a")), says: "its address is github.com"},
		{name: "unknown ATEAM_FORGE", origin: giteaOrigin, forge: "gitlab", says: "neither github nor gitea"},
		// No list: GITEA_URL, else origin, is the choice.
		{name: "gitea and a gitea host", origin: giteaOrigin, forge: "gitea", host: "gitea.example.test"},
		{name: "gitea and a plain host", origin: plainOrigin, forge: "gitea", host: "git.example.test"},
		{name: "gitea and GITEA_URL over a github.com origin", origin: githubOrigin, forge: "gitea", giteaURL: server, host: "forge.example.test"},
		{name: "GITEA_URL alone over a github.com origin", origin: githubOrigin, giteaURL: server, host: "forge.example.test"},
		{name: "GITEA_URL over another gitea origin", origin: giteaOrigin, giteaURL: server, host: "forge.example.test"},
		{name: "a gitea origin alone", origin: giteaOrigin, host: "gitea.example.test"},
		{name: "a plain origin alone", origin: plainOrigin, host: "git.example.test"},
		{name: "a host that only starts like github.com", origin: "https://github.com.example.test/o/a.git", forge: "gitea", host: "github.com.example.test"},
		// A committed list that matches, however its address is written.
		{name: "settings match origin", origin: giteaOrigin, settings: list(match), host: "gitea.example.test"},
		{name: "settings match GITEA_URL, not origin's host", origin: giteaOrigin, giteaURL: server, settings: list(gitea(server, "a")), host: "forge.example.test"},
		{name: "settings match with both providers", origin: giteaOrigin, settings: list(onGitHub + "," + match), host: "gitea.example.test"},
		{name: "settings match in another spelling", origin: giteaOrigin, settings: list(gitea("HTTPS://Gitea.Example.test.:443/", "A")), host: "gitea.example.test"},
		{name: "GITEA_URL in another spelling", origin: giteaOrigin, giteaURL: "https://Forge.example.test.:443/", settings: list(gitea(server, "a")), host: "Forge.example.test.:443"},
		{name: "settings match under a sub-path", origin: giteaOrigin, giteaURL: server + "/git", settings: list(gitea(server+"/git/", "a")), host: "forge.example.test"},
		{name: "settings match, saved differs", origin: giteaOrigin, settings: list(match), saved: saved(wrong), host: "gitea.example.test"},
		{name: "settings without a list", origin: giteaOrigin, settings: `{"version":1}`, host: "gitea.example.test"},
		// A committed list that does not: one server at two addresses looks the same as two servers.
		{name: "settings name another address than origin", origin: plainOrigin, settings: list(wrong), host: "git.example.test", anonymous: true, says: committed + " and origin" + differ},
		{name: "settings name another address than GITEA_URL", origin: giteaOrigin, giteaURL: server, settings: list(match), host: "forge.example.test", anonymous: true, says: committed + " and GITEA_URL with origin's repository" + differ},
		{name: "settings name both, gitea at another address", origin: giteaOrigin, settings: list(onGitHub + "," + wrong), host: "gitea.example.test", anonymous: true, says: differ},
		{name: "settings name another repository", origin: giteaOrigin, settings: list(gitea("https://gitea.example.test", "b")), host: "gitea.example.test", anonymous: true, says: differ},
		{name: "settings name another owner", origin: "https://gitea.example.test/p/a.git", settings: list(match), host: "gitea.example.test", anonymous: true, says: differ},
		{name: "settings name another port", origin: giteaOrigin, settings: list(gitea("https://gitea.example.test:8443", "a")), host: "gitea.example.test", anonymous: true, says: differ},
		{name: "settings name another scheme", origin: giteaOrigin, settings: list(gitea("http://gitea.example.test", "a")), host: "gitea.example.test", anonymous: true, says: differ},
		{name: "settings name another path", origin: giteaOrigin, settings: list(gitea("https://gitea.example.test/git", "a")), host: "gitea.example.test", anonymous: true, says: differ},
		{name: "settings name only github", origin: giteaOrigin, settings: list(onGitHub), host: "gitea.example.test", anonymous: true, says: committed + none + "origin"},
		{name: "settings name only github, ATEAM_FORGE gitea", origin: giteaOrigin, forge: "gitea", settings: list(onGitHub), host: "gitea.example.test", anonymous: true, says: committed + none},
		{name: "settings differ, saved matches", origin: giteaOrigin, settings: list(wrong), saved: saved(match), host: "gitea.example.test", anonymous: true, says: committed + " and origin" + differ},
		{name: "settings do not parse", origin: giteaOrigin, settings: "{", host: "gitea.example.test", anonymous: true, says: "the forge list cannot be checked"},
		// The list saved from the board, active or under a committed list since removed.
		{name: "saved matches", origin: giteaOrigin, saved: saved(onGitHub + "," + match), host: "gitea.example.test"},
		{name: "saved names another address than origin", origin: plainOrigin, saved: saved(wrong), host: "git.example.test", anonymous: true, says: savedList + " and origin" + differ},
		{name: "saved names another address than GITEA_URL", origin: giteaOrigin, giteaURL: server, saved: saved(onGitHub + "," + match), host: "forge.example.test", anonymous: true, says: savedList + " and GITEA_URL"},
		{name: "saved names only github", origin: giteaOrigin, saved: saved(onGitHub), host: "gitea.example.test", anonymous: true, says: savedList + none},
		{name: "restored matches, the old copy differs", origin: giteaOrigin, saved: restored(wrong, match), host: "gitea.example.test"},
		{name: "restored differs, the old copy matches", origin: giteaOrigin, saved: restored(match, wrong), host: "gitea.example.test", anonymous: true, says: savedList + " and origin" + differ},
		{name: "restored names only github", origin: giteaOrigin, saved: restored(match, onGitHub), host: "gitea.example.test", anonymous: true, says: savedList + none},
		{name: "a copy of a removed committed list", origin: giteaOrigin, saved: `{"forges_configured":true,"forges_from_settings":true,"forges":[` + wrong + `]}`, host: "gitea.example.test"},
		{name: "detected, not chosen", origin: giteaOrigin, saved: `{"forges":[` + wrong + `]}`, host: "gitea.example.test"},
		{name: "saved state cannot be opened", origin: giteaOrigin, saved: "a directory", host: "gitea.example.test", anonymous: true, says: "the saved forge list cannot be checked"},
	} {
		for _, args := range [][]string{{"12"}, {"--implementer", "claude:opus:high", "12"}} {
			for _, token := range []string{"sekret-read", ""} {
				t.Run(fmt.Sprintf("%s/%d args/token %v", tc.name, len(args), token != ""), func(t *testing.T) {
					for _, k := range forgeEnv {
						t.Setenv(k, "")
					}
					t.Setenv("ATEAM_FORGE", tc.forge)
					t.Setenv("GITEA_URL", tc.giteaURL)
					t.Setenv("ATEAM_TOKEN_READ", token)
					net := &hostLog{}
					prev := http.DefaultTransport
					http.DefaultTransport = net
					defer func() { http.DefaultTransport = prev }()
					root := t.TempDir()
					gitRun(t, root, "init", "-q")
					gitRun(t, root, "remote", "add", "origin", tc.origin)
					writeLaunchFile(t, root, ".agents/review-policy.json", `{"version":1,`+launchTiers+`}`)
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
						return reviewRequest(context.Background(), root, args, envOf(nil), &out, (&recorder{}).run)
					})
					wantCode, wantSeen, says := 2, []string(nil), tc.says
					if tc.host != "" {
						auth := ""
						if token != "" && !tc.anonymous {
							auth = "token sekret-read"
						}
						wantCode, wantSeen = 0, []string{tc.host + " " + auth}
						if token == "" {
							says = "" // nothing is withheld, so nothing is warned of
						}
					}
					if !slices.Equal(net.seen, wantSeen) {
						t.Fatalf("requests %q, want %q", net.seen, wantSeen)
					}
					if code != wantCode || (out.Len() > 0) != (wantCode == 0) || !strings.Contains(stderr, says) || (says == "") != (stderr == "") {
						t.Fatalf("exit %d, out %q, stderr %q; want exit %d naming %q", code, out.String(), stderr, wantCode, says)
					}
					if strings.Contains(stderr, "example.test") || strings.Contains(stderr, "sekret") {
						t.Fatalf("want no host or token in stderr: %s", stderr)
					}
				})
			}
		}
	}
}
