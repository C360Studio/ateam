// Package gatecmd is the command entry of the merge check, `ateam review
// gate`: which forge it reads, which status checks it requires and which token
// it reads with. It lives under internal/review/, a gate path
// (scripts/gate-files.sh), so a change to it waits for the owner's approval like
// the gate itself (#466). Its forge detection and read token are
// review.DetectForge and review.ReadToken, under internal/review/ for the same
// reason (#607). It is a subpackage because it still takes internal/state's
// ForgeConfig type, and internal/state imports internal/review.
package gatecmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/c360studio/ateam/internal/review"
	"github.com/c360studio/ateam/internal/state"
)

// Usage is the merge check's argument summary.
const Usage = "usage: ateam review gate [--awaiting] [--required-checks LIST] [PR]"

// errHelp is parseArgs's answer to a help request.
var errHelp = errors.New("help requested")

// gateArgs is what parseArgs reads. checks is nil when --required-checks was
// not given, so ATEAM_REQUIRED_CHECKS still decides.
type gateArgs struct {
	awaiting bool
	pr       string
	checks   []string
}

// parseArgs reads the merge check's arguments in any order: --awaiting, which
// is merge-check.yml's probe (#262) deciding whether the merge check is skipped
// while a code pull request awaits its review; --required-checks LIST (or
// --required-checks=LIST), the checks main's rules must require, so a
// repository whose check is not named Required needs no leading
// ATEAM_REQUIRED_CHECKS= that breaks prefix auto-approval (#721); and at most
// one pull request. An unknown flag or a second positional is an error, so a
// mistyped `task merge:check -- 12 13` is refused instead of checking #12 (#468
// D3). A --required-checks naming no check is an error too: falling back to the
// forge default could require fewer checks than the caller asked for.
func parseArgs(args []string) (gateArgs, error) {
	var g gateArgs
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help" || a == "help":
			return gateArgs{}, errHelp
		case a == "--awaiting":
			g.awaiting = true
		case a == "--required-checks" || strings.HasPrefix(a, "--required-checks="):
			v, ok := strings.CutPrefix(a, "--required-checks=")
			if !ok {
				if i+1 == len(args) {
					return gateArgs{}, errors.New("--required-checks needs a comma-separated list of checks")
				}
				i++
				v = args[i]
			}
			if g.checks = requiredChecks(v); len(g.checks) == 0 {
				return gateArgs{}, fmt.Errorf("--required-checks %q names no check", v)
			}
		case strings.HasPrefix(a, "-"):
			return gateArgs{}, fmt.Errorf("unknown flag %q", a)
		case g.pr == "":
			g.pr = a
		default:
			return gateArgs{}, fmt.Errorf("unexpected argument %q after pull request %s", a, g.pr)
		}
	}
	return g, nil
}

// Run is the merge check, `ateam review gate` (scripts/merge-check.sh runs it): exit 0 pass,
// 1 fail, 2 unavailable or a usage error. Arguments are read before any forge call.
func Run(root string, args []string) int {
	g, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		fmt.Println(Usage)
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "ateam review gate: %v\n%s\n", err, Usage)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	actions := os.Getenv("GITHUB_ACTIONS") == "true"
	event := os.Getenv("GITHUB_EVENT_NAME")
	// A pull-request run judges only the head its event was started for
	// (#593). The head comes from the event payload, not from an argument:
	// merge-check.yml runs from the pull request but builds this binary from
	// the base, which would misread an argument it does not know (design D5).
	head := ""
	if actions && (event == "pull_request" || event == "pull_request_target") {
		var err error
		if head, err = eventHead(os.Getenv("GITHUB_EVENT_PATH")); err != nil {
			fmt.Printf("merge-check: unavailable: %v\n", err)
			return 2
		}
	}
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
	opts := review.GateOptions{PR: g.pr, Actions: actions, Event: event, PolicyPath: filepath.Join(root, ".agents", "review-policy.json"),
		Checks: pickChecks(g.checks, os.Getenv("ATEAM_REQUIRED_CHECKS")), Awaiting: g.awaiting, Head: head}
	return review.Gate(ctx, os.Stdout, cfg, opts)
}

// eventHead reads pull_request.head.sha from the event payload at path, which
// GitHub and Gitea Actions both set as GITHUB_EVENT_PATH. An unset path, an
// unreadable or non-JSON file, or no head is an error: a run that cannot tell
// which head it was started for must not judge whichever head the forge shows.
// review.Gate checks the sha's shape.
func eventHead(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("GITHUB_EVENT_PATH is unset, so the event's pull_request.head.sha cannot be read")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("the event payload cannot be read: %w", err)
	}
	var ev struct {
		PullRequest struct {
			Head struct {
				SHA string `json:"sha"`
			} `json:"head"`
		} `json:"pull_request"`
	}
	if err := json.Unmarshal(data, &ev); err != nil {
		return "", fmt.Errorf("the event payload is not JSON: %w", err)
	}
	if ev.PullRequest.Head.SHA == "" {
		return "", fmt.Errorf("the event payload has no pull_request.head.sha")
	}
	return ev.PullRequest.Head.SHA, nil
}

// pickChecks is --required-checks when given, else ATEAM_REQUIRED_CHECKS (#721).
func pickChecks(flag []string, env string) []string {
	if flag != nil {
		return flag
	}
	return requiredChecks(env)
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
	if cfg := review.DetectForge(remote); cfg.Provider == "github" || cfg.Provider == "gitea" {
		return cfg, source, nil
	}
	return review.ForgeConfig{Provider: "github"}, "default: no origin forge", nil
}

// Token is the forge read token the merge check and `ateam review check` use.
func Token(ctx context.Context, cfg state.ForgeConfig) (string, error) {
	// Review evidence and the merge check only read the forge, so they take the read role (#160).
	if token := review.ReadToken(); token != "" {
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
