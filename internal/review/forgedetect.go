package review

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"unicode"
)

// Forge detection and the forge tokens live here, under internal/review/, a gate path (scripts/gate-files.sh),
// because the merge check (`ateam review gate`) picks its forge and read token with them (#607). internal/state
// keeps thin wrappers for its own callers.

// Forge credentials are named by operation, not by tool (#160): reads (board, sync, pickup, review evidence) use
// ATEAM_TOKEN_READ and writes (comments, labels, statuses, merges) use ATEAM_TOKEN_WRITE, so each token can carry
// only its role's scopes. Either one alone serves both roles.
const (
	envTokenRead  = "ATEAM_TOKEN_READ"
	envTokenWrite = "ATEAM_TOKEN_WRITE"
)

// ReadToken returns the trimmed token for forge reads: ATEAM_TOKEN_READ, else ATEAM_TOKEN_WRITE. It is empty when
// neither is set, and the caller then falls back to its forge's own token resolution.
func ReadToken() string { return FirstEnv(envTokenRead, envTokenWrite) }

// WriteToken returns the trimmed token for forge writes: ATEAM_TOKEN_WRITE, else ATEAM_TOKEN_READ. It is empty when
// neither is set, and the caller then falls back to its forge's own token resolution.
func WriteToken() string { return FirstEnv(envTokenWrite, envTokenRead) }

// FirstEnv returns the first named variable whose trimmed value is not empty; whitespace never suppresses a fallback.
func FirstEnv(names ...string) string {
	for _, name := range names {
		if v := strings.TrimSpace(os.Getenv(name)); v != "" {
			return v
		}
	}
	return ""
}

var sshRemoteRe = regexp.MustCompile(`^(?:ssh://)?git@([^:/]+)[:/]([^/]+)/([^/]+?)(?:\.git)?$`)

// ExplicitForge is the forge ATEAM_FORGE names, "github" or "gitea", else empty.
func ExplicitForge() string {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("ATEAM_FORGE"))); v == "github" || v == "gitea" {
		return v
	}
	return ""
}

// DetectForge determines whether a remote is on GitHub ("github"), Gitea ("gitea"), or neither ("local"),
// honouring ATEAM_FORGE, GITEA_URL and GITHUB_API_URL. It never reads a token. An explicit ATEAM_FORGE beats every
// host name (#823); GitHub chosen over a host named gitea has no Owner or Repo, because the same names on github.com
// may be a stranger's repository (see UnnamedRepository).
func DetectForge(remoteURL string) ForgeConfig {
	explicit := ExplicitForge()
	giteaURL := strings.TrimRight(strings.TrimSpace(os.Getenv("GITEA_URL")), "/")

	host, owner, repo := ParseGitRemote(remoteURL)
	giteaHost := strings.Contains(strings.ToLower(host), "gitea")
	if explicit == "gitea" || (explicit != "github" && (giteaURL != "" || giteaHost)) {
		base := giteaURL
		if base == "" && host != "" {
			base = "https://" + host
		}
		return ForgeConfig{Provider: "gitea", BaseURL: base, Owner: owner, Repo: repo}
	}
	if explicit == "github" || strings.Contains(strings.ToLower(host), "github.com") {
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("GITHUB_API_URL")), "/")
		if base == "" {
			base = "https://api.github.com"
		}
		if giteaHost {
			owner, repo = "", ""
		}
		return ForgeConfig{Provider: "github", BaseURL: base, Owner: owner, Repo: repo}
	}
	if host != "" && owner != "" && repo != "" {
		// Default self-hosted non-github git remotes to Gitea-compatible v1 API.
		return ForgeConfig{Provider: "gitea", BaseURL: "https://" + host, Owner: owner, Repo: repo}
	}
	return ForgeConfig{Provider: "local"}
}

// UnnamedRepository is the error for a target with no repository because ATEAM_FORGE chose GitHub and origin names
// none there (see DetectForge); nil for any other target, which its caller validates.
func UnnamedRepository(owner, repo string) error {
	if owner != "" || repo != "" || ExplicitForge() != "github" {
		return nil
	}
	return errors.New("ATEAM_FORGE is github, but origin is missing or on a server named gitea, so it names no GitHub repository: unset ATEAM_FORGE, or, for sync, pickup and handoff, name the repository in the forges list of .agents/ateam.json")
}

var errDialStopped = errors.New("dial stopped")

// CheckGiteaAddress refuses a Gitea address that is github.com or a name under it, where a Gitea token must not go
// (#823). The host judged is the one net/http would dial: a throwaway transport does its own internationalized-name
// conversion and is stopped in its dial hook, before any connection. Its converter is not exported, and a failed
// conversion leaves non-ASCII bytes in the host.
func CheckGiteaAddress(baseURL string) error {
	host := ""
	if u, err := url.Parse(baseURL); err == nil && u.Host != "" {
		t := &http.Transport{DialContext: func(_ context.Context, _, addr string) (net.Conn, error) {
			host, _, _ = net.SplitHostPort(addr)
			return nil, errDialStopped
		}}
		_, err := t.RoundTrip(&http.Request{Method: http.MethodGet, URL: &url.URL{Scheme: u.Scheme, Host: u.Host}, Header: http.Header{}})
		if !errors.Is(err, errDialStopped) {
			host = ""
		}
	}
	host = strings.TrimRight(strings.ToLower(host), ".")
	problem := ""
	switch {
	case host == "" || strings.ContainsFunc(host, func(r rune) bool { return r > unicode.MaxASCII }):
		problem = "the Gitea address has no host name the network can use"
	case host == "github.com" || strings.HasSuffix(host, ".github.com"):
		problem = "the Gitea address is GitHub's"
	default:
		return nil
	}
	fix := "set GITEA_URL to your Gitea server"
	if ExplicitForge() == "github" {
		fix = "ATEAM_FORGE is github, which ignores GITEA_URL: unset ATEAM_FORGE or set it to gitea, and " + fix
	}
	return errors.New(problem + ", so nothing was sent: " + fix + ", or correct base_url in the forges list if you committed or saved one")
}

// ParseGitRemote extracts host, owner, and repo name from SSH or HTTPS git remote URLs.
func ParseGitRemote(remoteURL string) (host, owner, repo string) {
	remoteURL = strings.TrimSpace(remoteURL)
	if remoteURL == "" {
		return "", "", ""
	}
	if m := sshRemoteRe.FindStringSubmatch(remoteURL); len(m) == 4 {
		return m[1], m[2], strings.TrimSuffix(m[3], ".git")
	}
	u, err := url.Parse(remoteURL)
	if err != nil || u.Host == "" {
		return "", "", ""
	}
	host = u.Host
	// An ssh:// port is the SSH port, not the web port the API URL is built from (#291).
	if u.Scheme == "ssh" && u.Port() != "" {
		host = strings.TrimSuffix(host, ":"+u.Port())
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return host, "", ""
	}
	return host, parts[len(parts)-2], strings.TrimSuffix(parts[len(parts)-1], ".git")
}
