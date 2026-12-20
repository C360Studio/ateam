package review

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// Fake credentials only; no real token is read or printed.
const (
	fakeRead  = "fake-read"
	fakeWrite = "fake-write"
)

// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestForgeTokenRoleResolution(t *testing.T) {
	for _, tc := range []struct {
		name, read, write   string
		wantRead, wantWrite string
	}{
		{name: "neither set leaves the forge fallback"},
		{name: "separate tokens", read: fakeRead, write: fakeWrite, wantRead: fakeRead, wantWrite: fakeWrite},
		{name: "read only serves writes", read: fakeRead, wantRead: fakeRead, wantWrite: fakeRead},
		{name: "write only serves reads", write: fakeWrite, wantRead: fakeWrite, wantWrite: fakeWrite},
		{name: "whitespace read is unset", read: " \t", write: fakeWrite, wantRead: fakeWrite, wantWrite: fakeWrite},
		{name: "values are trimmed", read: " " + fakeRead + "\n", write: "\t" + fakeWrite + " ", wantRead: fakeRead, wantWrite: fakeWrite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ATEAM_TOKEN_READ", tc.read)
			t.Setenv("ATEAM_TOKEN_WRITE", tc.write)
			if got := ReadToken(); got != tc.wantRead {
				t.Errorf("ReadToken() = %q, want %q", got, tc.wantRead)
			}
			if got := WriteToken(); got != tc.wantWrite {
				t.Errorf("WriteToken() = %q, want %q", got, tc.wantWrite)
			}
		})
	}
}

// Every combination of ATEAM_FORGE, GITEA_URL and the kind of origin, as literals (#823). The rows with ATEAM_FORGE
// unset are what DetectForge answered before it.
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestDetectForgeExplicitChoice(t *testing.T) {
	origins := []string{"", "https://github.com/o/a.git", "https://Gitea.example.test/o/a.git", "https://git.example.test/o/a.git", "git@github-work:o/a.git"}
	const (
		server = "https://forge.example.test"
		gh     = "github https://api.github.com o/a"
		noRepo = "github https://api.github.com /"
	)
	onServer := [5]string{"gitea " + server + " /", "gitea " + server + " o/a", "gitea " + server + " o/a", "gitea " + server + " o/a", "gitea " + server + " o/a"}
	onGitHubCom := [5]string{"gitea https://github.com /", "gitea https://github.com o/a", "gitea https://github.com o/a", "gitea https://github.com o/a", "gitea https://github.com o/a"}
	chosenGitHub := [5]string{noRepo, gh, noRepo, gh, gh}
	for _, tc := range []struct {
		forges   []string
		giteaURL string
		want     [5]string // one per origin
	}{
		{[]string{"", "gitlab"}, "", [5]string{"local  /", gh, "gitea https://Gitea.example.test o/a", "gitea https://git.example.test o/a", "gitea https://github-work o/a"}},
		{[]string{"", "gitlab"}, server, onServer},
		{[]string{"", "gitlab"}, "https://github.com", onGitHubCom},
		{[]string{"github", " GitHub\n"}, "", chosenGitHub},
		{[]string{"github", " GitHub\n"}, server, chosenGitHub},
		{[]string{"github", " GitHub\n"}, "https://github.com", chosenGitHub},
		{[]string{"gitea", "\tGITEA "}, "", [5]string{"gitea  /", "gitea https://github.com o/a", "gitea https://Gitea.example.test o/a", "gitea https://git.example.test o/a", "gitea https://github-work o/a"}},
		{[]string{"gitea", "\tGITEA "}, server, onServer},
		{[]string{"gitea", "\tGITEA "}, "https://github.com", onGitHubCom},
	} {
		for _, forge := range tc.forges {
			for i, origin := range origins {
				t.Setenv("ATEAM_FORGE", forge)
				t.Setenv("GITEA_URL", tc.giteaURL)
				t.Setenv("GITHUB_API_URL", "")
				cfg := DetectForge(origin)
				if got := cfg.Provider + " " + cfg.BaseURL + " " + cfg.Owner + "/" + cfg.Repo; got != tc.want[i] {
					t.Errorf("ATEAM_FORGE=%q GITEA_URL=%q origin %q: got %q, want %q", forge, tc.giteaURL, origin, got, tc.want[i])
				}
			}
		}
	}
}

const (
	onGitHubError = "the Gitea address is GitHub's, so nothing was sent: set GITEA_URL to your Gitea server, or correct base_url in the forges list if you committed or saved one"
	noHostError   = "the Gitea address has no host name the network can use, so nothing was sent: set GITEA_URL to your Gitea server, or correct base_url in the forges list if you committed or saved one"
)

// countingTransport answers 404 and counts, so a test that fails sends nothing either.
type countingTransport struct{ calls atomic.Int32 }

func (c *countingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	c.calls.Add(1)
	return &http.Response{StatusCode: http.StatusNotFound, Header: http.Header{}, Body: http.NoBody}, nil
}

// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestGiteaAddressIsNotGitHub(t *testing.T) {
	t.Setenv("ATEAM_FORGE", "gitea")
	for _, tc := range []struct{ base, want string }{
		{"https://github.com", onGitHubError},
		{"https://GitHub.com.:443", onGitHubError},
		{"https://github.com../x", onGitHubError},
		{"https://api.github.com", onGitHubError},
		{"https://github\u3002com", onGitHubError},
		{"https://github\uff0ecom", onGitHubError},
		{"https://github\uff61com", onGitHubError},
		{"https://\uff47ithub.com", onGitHubError},
		{"https://%EF%BD%87ithub.com", onGitHubError},
		{"https://ssh.github\u3002com", onGitHubError},
		{"https://\u0660a\u05d0.example.test", noHostError}, // mixed direction: the conversion fails
		{"https://notgithub.com", ""},
		{"https://github.com.example.test", ""},
		{"https://b\u00fccher.example.test:3000/git", ""},
		{"https://gitea.example.test:3000/base", ""},
		{"http://127.0.0.1:3000", ""},
		{"http://[::1]:3000", ""},
	} {
		sent := &countingTransport{}
		_, err := ReadPullRequest(context.Background(), &http.Client{Transport: sent}, ForgeConfig{Provider: "gitea", BaseURL: tc.base, Owner: "o", Repo: "a", Token: fakeRead}, 7)
		if tc.want == "" {
			if sent.calls.Load() == 0 {
				t.Errorf("%s: not read: %v", tc.base, err)
			}
			continue
		}
		if err == nil || err.Error() != tc.want || sent.calls.Load() != 0 {
			t.Errorf("%s: %d requests, err %v; want none and %q", tc.base, sent.calls.Load(), err, tc.want)
		}
	}
	for _, base := range []string{"", "https://", "/path", "https://a b.example.test", "ftp://gitea.example.test"} {
		if err := CheckGiteaAddress(base); err == nil || err.Error() != noHostError {
			t.Errorf("%q: err %v, want %q", base, err, noHostError)
		}
	}
	t.Setenv("ATEAM_FORGE", "github")
	want := "the Gitea address is GitHub's, so nothing was sent: ATEAM_FORGE is github, which ignores GITEA_URL: unset ATEAM_FORGE or set it to gitea, and set GITEA_URL to your Gitea server, or correct base_url in the forges list if you committed or saved one"
	if err := CheckGiteaAddress("https://api.github.com"); err == nil || err.Error() != want {
		t.Errorf("err %v, want %q", err, want)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestGiteaAddressCheckOpensNoConnection(t *testing.T) {
	var opened atomic.Int32
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			opened.Add(1)
		}
	}
	srv.Start()
	defer srv.Close()
	if err := CheckGiteaAddress(srv.URL); err != nil {
		t.Fatal(err)
	}
	// The control request proves the counter counts; connections are accepted in order, so one from the check would
	// be counted before it.
	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if n := opened.Load(); n != 1 {
		t.Errorf("%d connections, want only the control request's", n)
	}
}

// review check reads what DetectForge found, so this is its refusal when GitHub is chosen over a gitea host.
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestGitHubOverGiteaHostNamesTheFix(t *testing.T) {
	t.Setenv("ATEAM_FORGE", "github")
	t.Setenv("GITEA_URL", "")
	t.Setenv("GITHUB_API_URL", "")
	sent := &countingTransport{}
	cfg := DetectForge("https://gitea.example.test/o/a.git")
	_, err := ReadPullRequest(context.Background(), &http.Client{Transport: sent}, cfg, 7)
	const want = "ATEAM_FORGE is github, but origin is missing or on a server named gitea, so it names no GitHub repository: unset ATEAM_FORGE, or, for sync, pickup and handoff, name the repository in the forges list of .agents/ateam.json"
	if err == nil || err.Error() != want || sent.calls.Load() != 0 {
		t.Errorf("%d requests, err %v; want none and %q", sent.calls.Load(), err, want)
	}
	// Without the choice the validation answers as before.
	t.Setenv("ATEAM_FORGE", "")
	if _, err := ReadPullRequest(context.Background(), &http.Client{Transport: sent}, cfg, 7); err == nil || !strings.Contains(err.Error(), "valid owner and repository") {
		t.Errorf("err %v, want the owner and repository refusal", err)
	}
}
