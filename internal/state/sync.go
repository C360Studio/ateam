package state

import (
	"context"
	"fmt"
)

// SyncResult is what an explicit sync reports: the card count, the forge synced and, when commit statuses are
// enabled, what was posted. StatusWarning carries a commit-status error, which never fails the sync (#302).
type SyncResult struct {
	Synced        int           `json:"synced"`
	Forge         ForgeConfig   `json:"forge"`
	Statuses      *StatusResult `json:"statuses,omitempty"`
	StatusWarning string        `json:"-"`
}

// Sync is the explicit forge sync behind `ateam state sync` and the ateam_state MCP `sync` action (#642): it reads
// the forge's cards and milestones into the cache and, when enabled, writes commit statuses. An empty provider
// syncs the configured forge; the caller validates a named one.
func Sync(ctx context.Context, root string, provider ForgeProvider) (SyncResult, error) {
	st, err := Refresh(ctx, root, false)
	if err != nil {
		return SyncResult{}, err
	}
	cfg, unconfigured := st.Forge, false
	if provider != "" {
		if resolved := st.ResolveForge(provider); resolved.Provider != "" {
			cfg = resolved
		} else {
			cfg.Provider, unconfigured = provider, true
		}
	}
	_, cards, err := readForge(ctx, root, cfg, unconfigured)
	if err != nil {
		return SyncResult{}, err
	}
	out := SyncResult{Synced: len(cards), Forge: cfg}
	// Only an explicit sync and posting handoffs write commit statuses; pickup, prune, board and UI syncs never do.
	if (cfg.Provider == ForgeGitHub || cfg.Provider == ForgeGitea) && CommitStatusesEnabled(root) {
		res, err := SyncCommitStatuses(ctx, root, cfg, st.Git.DefaultRemoteRef, cards)
		if err != nil {
			out.StatusWarning = fmt.Sprintf("warning: commit statuses: %v (%s)", err, res)
		}
		out.Statuses = &res
	}
	return out, nil
}

// readForge reads cfg's cards and milestones and publishes them (see PublishForgeRead for unconfigured), returning the updated state and the cards read.
func readForge(ctx context.Context, root string, cfg ForgeConfig, unconfigured bool) (*State, []BoardCard, error) {
	cards, err := SyncForgeBoard(ctx, root, cfg)
	if err != nil {
		return nil, nil, err
	}
	milestones, milestonesErr := SyncForgeMilestones(ctx, root, cfg)
	st, err := Update(root, func(cur *State) error {
		return cur.PublishForgeRead(cfg, unconfigured, cards, milestones, milestonesErr)
	})
	return st, cards, err
}
