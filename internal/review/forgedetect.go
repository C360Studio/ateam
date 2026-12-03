package review

import (
	"net/url"
	"os"
	"regexp"
	"strings"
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

// DetectForge determines whether a remote is on GitHub ("github"), Gitea ("gitea"), or neither ("local"),
// honouring ATEAM_FORGE, GITEA_URL and GITHUB_API_URL. It never reads a token.
func DetectForge(remoteURL string) ForgeConfig {
	explicit := strings.ToLower(strings.TrimSpace(os.Getenv("ATEAM_FORGE")))
	giteaURL := strings.TrimRight(strings.TrimSpace(os.Getenv("GITEA_URL")), "/")

	host, owner, repo := ParseGitRemote(remoteURL)
	if explicit == "gitea" || (giteaURL != "" && explicit != "github") || strings.Contains(strings.ToLower(host), "gitea") {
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
		return ForgeConfig{Provider: "github", BaseURL: base, Owner: owner, Repo: repo}
	}
	if host != "" && owner != "" && repo != "" {
		// Default self-hosted non-github git remotes to Gitea-compatible v1 API.
		return ForgeConfig{Provider: "gitea", BaseURL: "https://" + host, Owner: owner, Repo: repo}
	}
	return ForgeConfig{Provider: "local"}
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
