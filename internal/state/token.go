package state

import (
	"context"
	"os"
	"os/exec"

	"github.com/c360studio/ateam/internal/review"
)

// ReadToken returns the trimmed token for forge reads (review.ReadToken, #160). It lives in internal/review, a gate
// path, because the merge check reads with it (#607).
func ReadToken() string { return review.ReadToken() }

// WriteToken returns the trimmed token for forge writes (review.WriteToken, #160).
func WriteToken() string { return review.WriteToken() }

// giteaToken returns the role token, else the Gitea token resolution that predates roles.
func giteaToken(role string) string {
	if role != "" {
		return role
	}
	return review.FirstEnv("GITEA_TOKEN", "ATEAM_GITEA_TOKEN")
}

// ghCommand builds a gh invocation that authenticates with the role token as GH_TOKEN when one is set, and with
// gh's own resolution (GH_TOKEN, GITHUB_TOKEN, gh auth) otherwise.
func ghCommand(ctx context.Context, role string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "gh", args...)
	if role != "" {
		// The last duplicate key wins in exec, so this overrides an inherited GH_TOKEN.
		cmd.Env = append(os.Environ(), "GH_TOKEN="+role)
	}
	return cmd
}
