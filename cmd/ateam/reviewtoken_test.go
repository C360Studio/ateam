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
	if r.URL.Path != "/api/v1/repos/o/a/pulls/12" {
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

// A request whose explicit forge choice and resolved forge disagree contacts no server and launches nothing; one
// where they agree still reads with the token. The wrong behavior this catches is a role token sent to a Gitea host
// under an explicit GitHub choice, whichever way it was made, or to github.com under an explicit Gitea one (PR #822
// review).
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
// spec: openspec/specs/model-review/spec.md#Requirement: Review request spec
func TestReviewRequestForgeConflict(t *testing.T) {
	const (
		giteaOrigin  = "https://gitea.example.test/o/a.git"
		plainOrigin  = "https://git.example.test/o/a.git"
		githubOrigin = "https://github.com/o/a.git"
		server       = "https://forge.example.test"
		onGitHub     = `{"provider":"github","owner":"o","repo":"a"}`
		onGitea      = `{"provider":"gitea","base_url":"https://other.example.test","owner":"o","repo":"b"}`
		conflict     = "forge conflict: "
	)
	settings := func(forges string) string { return `{"version":1,"forges":[` + forges + `]}` }
	for _, tc := range []struct {
		name, origin, forge, giteaURL string
		settings, saved               string // .agents/ateam.json and .ateam/state.json
		host                          string // the one host read, or "" when the request must be refused
		says                          string
	}{
		// ATEAM_FORGE against what GITEA_URL and origin resolve to.
		{name: "github over a gitea host and GITEA_URL", origin: giteaOrigin, forge: "github", giteaURL: server, says: conflict + "ATEAM_FORGE is github"},
		{name: "github over a gitea host", origin: giteaOrigin, forge: "github", says: conflict + "ATEAM_FORGE is github"},
		{name: "github in other case and spaces", origin: giteaOrigin, forge: " GitHub ", says: conflict + "ATEAM_FORGE is github"},
		{name: "gitea over a github.com origin", origin: githubOrigin, forge: "gitea", says: conflict + "Gitea is selected"},
		{name: "gitea over an ssh.github.com origin", origin: "ssh://git@ssh.github.com:443/o/a.git", forge: "gitea", says: conflict + "Gitea is selected"},
		{name: "GITEA_URL naming github.com", origin: githubOrigin, giteaURL: "https://GitHub.com", says: conflict + "Gitea is selected"},
		{name: "unknown ATEAM_FORGE", origin: giteaOrigin, forge: "gitlab", says: "neither github nor gitea"},
		{name: "gitea and a gitea host", origin: giteaOrigin, forge: "gitea", host: "gitea.example.test"},
		{name: "gitea and a plain host", origin: plainOrigin, forge: "gitea", host: "git.example.test"},
		{name: "gitea and GITEA_URL over a github.com origin", origin: githubOrigin, forge: "gitea", giteaURL: server, host: "forge.example.test"},
		{name: "GITEA_URL alone over a github.com origin", origin: githubOrigin, giteaURL: server, host: "forge.example.test"},
		{name: "nothing explicit, a gitea host", origin: giteaOrigin, host: "gitea.example.test"},
		{name: "nothing explicit, a plain host", origin: plainOrigin, host: "git.example.test"},
		// The committed list, which a saved one never overrides.
		{name: "settings name only github", origin: giteaOrigin, settings: settings(onGitHub), says: conflict + ".agents/ateam.json names only GitHub"},
		{name: "settings name only github, ATEAM_FORGE gitea", origin: giteaOrigin, forge: "gitea", settings: settings(onGitHub), says: conflict + ".agents/ateam.json names only GitHub"},
		{name: "settings name only github, saved gitea", origin: giteaOrigin, settings: settings(onGitHub), saved: `{"forges_configured":true,"forges":[` + onGitea + `]}`, says: conflict + ".agents/ateam.json names only GitHub"},
		{name: "settings do not parse", origin: giteaOrigin, settings: "{", says: ".agents/ateam.json"},
		{name: "settings name gitea at another address", origin: giteaOrigin, settings: settings(onGitea), host: "gitea.example.test"},
		{name: "settings name both", origin: giteaOrigin, settings: settings(onGitHub + "," + onGitea), host: "gitea.example.test"},
		{name: "settings name gitea, saved only github", origin: giteaOrigin, settings: settings(onGitea), saved: `{"forges_configured":true,"forges":[` + onGitHub + `]}`, host: "gitea.example.test"},
		{name: "settings without a list", origin: giteaOrigin, settings: `{"version":1}`, host: "gitea.example.test"},
		// The list saved from the board.
		{name: "saved list names only github", origin: giteaOrigin, saved: `{"forges_configured":true,"forges":[` + onGitHub + `]}`, says: conflict + "the forge list saved in .ateam/state.json names only GitHub"},
		{name: "saved github list under a removed committed one", origin: giteaOrigin, saved: `{"forges_configured":true,"forges_from_settings":true,"forges":[` + onGitea + `],"board_forges":{"forges":[` + onGitHub + `]}}`, says: conflict + "the forge list saved"},
		{name: "saved state cannot be opened", origin: giteaOrigin, saved: "a directory", says: "read state cache"},
		{name: "saved list names gitea", origin: giteaOrigin, saved: `{"forges_configured":true,"forges":[` + onGitHub + "," + onGitea + `]}`, host: "gitea.example.test"},
		{name: "a copy of a removed committed list", origin: giteaOrigin, saved: `{"forges_configured":true,"forges_from_settings":true,"forges":[` + onGitHub + `]}`, host: "gitea.example.test"},
		{name: "detected github, not chosen", origin: giteaOrigin, saved: `{"forges":[` + onGitHub + `]}`, host: "gitea.example.test"},
	} {
		for _, args := range [][]string{{"12"}, {"--implementer", "claude:opus:high", "12"}} {
			t.Run(fmt.Sprintf("%s/%d args", tc.name, len(args)), func(t *testing.T) {
				for _, k := range forgeEnv {
					t.Setenv(k, "")
				}
				t.Setenv("ATEAM_FORGE", tc.forge)
				t.Setenv("GITEA_URL", tc.giteaURL)
				t.Setenv("ATEAM_TOKEN_READ", "sekret-read")
				net := &hostLog{}
				prev := http.DefaultTransport
				http.DefaultTransport = net
				defer func() { http.DefaultTransport = prev }()
				root := t.TempDir()
				gitRun(t, root, "init", "-q")
				gitRun(t, root, "remote", "add", "origin", tc.origin)
				writeLaunchFile(t, root, ".agents/review-policy.json", `{"version":1,"review_launch":"agent",`+launchTiers+`}`)
				writeLaunchFile(t, root, ".agents/hosts/fake.toml", "[launch]\ncommand = [\"hostctl\", \"{sha}\"]\n")
				if tc.settings != "" {
					writeLaunchFile(t, root, ".agents/ateam.json", tc.settings)
				}
				if tc.saved == "a directory" {
					writeLaunchFile(t, root, ".ateam/state.json/file", "")
				} else if tc.saved != "" {
					writeLaunchFile(t, root, ".ateam/state.json", tc.saved)
				}
				var out bytes.Buffer
				var rec recorder
				code, stderr := captureStderr(t, func() int {
					return reviewRequest(context.Background(), root, args, envOf(map[string]string{"ATEAM_HOST": "fake"}), &out, rec.run)
				})
				wantCode, wantCalls, wantSeen := 2, 0, []string(nil)
				if tc.host != "" {
					wantCode, wantCalls, wantSeen = 0, 1, []string{tc.host + " token sekret-read"}
				}
				if !slices.Equal(net.seen, wantSeen) {
					t.Fatalf("requests %q, want %q", net.seen, wantSeen)
				}
				if code != wantCode || len(rec.calls) != wantCalls || (out.Len() > 0) != (wantCalls > 0) || !strings.Contains(stderr, tc.says) {
					t.Fatalf("exit %d, %d launches, out %q, stderr %q; want exit %d, %d launches, naming %q", code, len(rec.calls), out.String(), stderr, wantCode, wantCalls, tc.says)
				}
				if strings.Contains(stderr, "example.test") || strings.Contains(stderr, "sekret") {
					t.Fatalf("stderr shows a host or token: %s", stderr)
				}
			})
		}
	}
}
