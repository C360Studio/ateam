package main

import (
	"context"
	"net/http"
	"time"

	"github.com/c360studio/ateam/internal/bootstrap"
	"github.com/c360studio/ateam/internal/review"
	"github.com/c360studio/ateam/internal/review/gatecmd"
	"github.com/c360studio/ateam/internal/state"
)

// doctorModels runs the network half of the model-table check (#505 D4, D5); plain doctor never calls it because it
// runs in task verify on CI.
func doctorModels(root string) (map[string]string, []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 10 * time.Second}
	status, warnings := bootstrap.CheckProviderModels(ctx, root, client, bootstrap.DefaultModelEndpoints, time.Now())
	status["pull_requests"] = "not checked: no origin remote"
	if remote, err := review.GitRemote(ctx, root); err == nil {
		cfg := state.DetectForge(ctx, root, remote)
		token, _ := gatecmd.Token(ctx, cfg)
		var prWarnings []string
		status["pull_requests"], prWarnings = bootstrap.CheckRecentPRModels(ctx, root, client, bootstrap.ForgeTarget{
			Provider: string(cfg.Provider), BaseURL: cfg.BaseURL, Owner: cfg.Owner, Repo: cfg.Repo, Token: token,
		})
		warnings = append(warnings, prWarnings...)
	}
	return status, warnings
}
