// Package gatecmd is the command entry of the merge check, `ateam review
// gate`: which forge it reads, which status checks it requires and which token
// it reads with. It lives under internal/review/, a gate path
// (scripts/gate-files.sh), so a change to it waits for the owner's approval like
// the gate itself (#466). It is a subpackage because internal/state, whose
// forge detection and tokens it uses, imports internal/review.
package gatecmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/c360studio/ateam/internal/review"
	"github.com/c360studio/ateam/internal/state"
)

// Run is the merge check, `ateam review gate` (scripts/merge-check.sh runs it): exit 0 pass,
// 1 fail, 2 unavailable.
func Run(root string, args []string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	actions := os.Getenv("GITHUB_ACTIONS") == "true"
	cfg, source, err := Forge(ctx, root, actions)
	if err != nil {
		fmt.Printf("merge-check: unavailable: %v\n", err)
		return 2
	}
	repo := cfg.Owner + "/" + cfg.Repo
	if repo == "/" {
		repo = "(resolved by gh)"
	}
	// The host is not printed: a self-hosted forge's name stays out of public logs.
	fmt.Printf("merge-check: forge=%s repo=%s (from %s)\n", cfg.Provider, repo, source)
	if cfg.Provider == string(state.ForgeGitea) {
		token, err := Token(ctx, state.ForgeConfig{Provider: state.ForgeGitea})
		if err != nil {
			fmt.Printf("merge-check: unavailable: %v\n", err)
			return 2
		}
		cfg.Token = token
	}
	// --awaiting is merge-check.yml's probe (#262): it decides whether the
	// merge check is skipped while a code pull request awaits its review.
	// --head <sha> is the event's head commit (#593), checked by the gate.
	awaiting, head := false, ""
	for len(args) > 0 {
		if args[0] == "--awaiting" {
			awaiting, args = true, args[1:]
		} else if args[0] == "--head" && len(args) > 1 {
			// An empty value would silently judge any head: a workflow that
			// lost its event head must fail, not pass unpinned.
			if head = args[1]; head == "" {
				fmt.Println("merge-check: unavailable: --head is empty; pass the event's pull_request.head.sha")
				return 2
			}
			args = args[2:]
		} else {
			break
		}
	}
	pr := ""
	if len(args) > 0 {
		pr = args[0]
	}
	opts := review.GateOptions{PR: pr, Actions: actions, Event: os.Getenv("GITHUB_EVENT_NAME"), PolicyPath: filepath.Join(root, ".agents", "review-policy.json"),
		Checks: requiredChecks(os.Getenv("ATEAM_REQUIRED_CHECKS")), Awaiting: awaiting, Head: head}
	return review.Gate(ctx, os.Stdout, cfg, opts)
}

// requiredChecks splits ATEAM_REQUIRED_CHECKS on commas; unset or blank leaves
// the gate's per-forge default (#255).
func requiredChecks(v string) []string {
	var out []string
	for _, c := range strings.Split(v, ",") {
		if c = strings.TrimSpace(c); c != "" {
			out = append(out, c)
		}
	}
	return out
}

// Forge picks the forge the merge check (and review request and notify) reads: ATEAM_FORGE when set; under
// Actions, GITHUB_SERVER_URL (Gitea Actions sets it to the Gitea root) with
// GITHUB_REPOSITORY; otherwise origin. With none of them it is GitHub through
// gh, which resolves the repository itself, as the shell script always did.
func Forge(ctx context.Context, root string, actions bool) (review.ForgeConfig, string, error) {
	explicit := strings.ToLower(strings.TrimSpace(os.Getenv("ATEAM_FORGE")))
	if explicit != "" && explicit != "github" && explicit != "gitea" {
		return review.ForgeConfig{}, "", fmt.Errorf("ATEAM_FORGE=%s is neither github nor gitea", explicit)
	}
	server := strings.TrimRight(strings.TrimSpace(os.Getenv("GITHUB_SERVER_URL")), "/")
	if actions && server != "" {
		provider, source := "gitea", "GITHUB_SERVER_URL"
		if server == "https://github.com" {
			provider = "github"
		}
		if explicit != "" {
			provider, source = explicit, "ATEAM_FORGE"
		}
		owner, repo, ok := strings.Cut(os.Getenv("GITHUB_REPOSITORY"), "/")
		if !ok || owner == "" || repo == "" || strings.Contains(repo, "/") {
			return review.ForgeConfig{}, "", fmt.Errorf("GITHUB_REPOSITORY is not owner/repo")
		}
		return review.ForgeConfig{Provider: provider, BaseURL: server, Owner: owner, Repo: repo}, source, nil
	}
	source := "origin"
	if explicit != "" {
		source = "ATEAM_FORGE"
	}
	remote, err := review.GitRemote(ctx, root)
	if err != nil {
		remote = ""
	}
	cfg := state.DetectForge(ctx, root, remote)
	switch cfg.Provider {
	case state.ForgeGitHub, state.ForgeGitea:
		return review.ForgeConfig{Provider: string(cfg.Provider), BaseURL: cfg.BaseURL, Owner: cfg.Owner, Repo: cfg.Repo}, source, nil
	}
	return review.ForgeConfig{Provider: "github"}, "default: no origin forge", nil
}

// Token is the forge read token the merge check and `ateam review check` use.
func Token(ctx context.Context, cfg state.ForgeConfig) (string, error) {
	// Review evidence and the merge check only read the forge, so they take the read role (#160).
	if token := state.ReadToken(); token != "" {
		return token, nil
	}
	if cfg.Provider == state.ForgeGitea {
		if token := strings.TrimSpace(os.Getenv("GITEA_TOKEN")); token != "" {
			return token, nil
		}
		return strings.TrimSpace(os.Getenv("ATEAM_GITEA_TOKEN")), nil
	}
	if token := strings.TrimSpace(os.Getenv("GH_TOKEN")); token != "" {
		return token, nil
	}
	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		return token, nil
	}
	// Never send credentials from the default gh account to a configured endpoint.
	if cfg.BaseURL != "https://api.github.com" {
		return "", nil
	}
	cmd := exec.CommandContext(ctx, "gh", "auth", "token", "--hostname", "github.com")
	out, err := cmd.Output()
	if err != nil {
		return "", nil
	} // Public read-only repositories do not need a token.
	return strings.TrimSpace(string(out)), nil
}
