package state

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"time"
)

// ReviewRequest is one review request ateam review request handed to a host: a launch it ran or printed, or a
// re-review sent back to the reviewer's session (#327). It lives in the requesting checkout's cache so pickup from
// any local checkout still lists it after the requester's session has exited.
type ReviewRequest struct {
	Forge  string `json:"forge"`
	PR     int    `json:"pr"`
	SHA    string `json:"sha"`
	Agent  string `json:"agent,omitempty"`
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
	Host   string `json:"host,omitempty"`
	// ReturnTo is the requester's session, which the reviewer notifies; Requester is the requesting checkout's branch.
	ReturnTo  string `json:"return_to,omitempty"`
	Requester string `json:"requester,omitempty"`
	// ReviewerSession is known only for a same-session re-review: a fresh launch is text the agent follows, so
	// ateam never learns the new pane or conversation.
	// shortcut: no reviewer id for a fresh launch, upgrade when a host manifest returns one.
	ReviewerSession string `json:"reviewer_session,omitempty"`
	// Launch is the launch disposition: printed or executed.
	Launch string    `json:"launch"`
	At     time.Time `json:"at"`
}

// RecordReviewRequest keeps r as the one request for its forge and PR, and drops requests whose PR this cache holds
// as done, so the list never outgrows the open PRs a checkout asked about.
func (st *State) RecordReviewRequest(r ReviewRequest) {
	kept := st.ReviewRequests[:0]
	for _, old := range st.ReviewRequests {
		if (old.Forge == r.Forge && old.PR == r.PR) || st.reviewRequestDone(old) {
			continue
		}
		kept = append(kept, old)
	}
	st.ReviewRequests = append(kept, r)
}

// reviewRequestDone reports whether this cache shows the request answered: its PR card is done, or that card's
// review record names the requested commit. An absent card is not completion: the PR may never have been synced here.
func (st *State) reviewRequestDone(r ReviewRequest) bool {
	for _, c := range st.Cards {
		if c.Type != "pr" || c.Number != r.PR || c.Forge != r.Forge {
			continue
		}
		return c.Column == "done" || c.Merged || (c.Review != nil && SameCommitSHA(c.Review.SHA, r.SHA))
	}
	return false
}

// writePickupReviewRequests prints the Review requests: block, the newest outstanding request per forge and PR from
// this cache and the given other worktree caches. It reads no file and calls no forge, so session-start stays in budget.
func writePickupReviewRequests(b *strings.Builder, st *State, others []ReviewRequest) {
	newest := map[string]ReviewRequest{}
	for _, r := range append(append([]ReviewRequest(nil), st.ReviewRequests...), others...) {
		key := fmt.Sprintf("%s#%d", r.Forge, r.PR)
		if prev, ok := newest[key]; !ok || r.At.After(prev.At) {
			newest[key] = r
		}
	}
	var open []ReviewRequest
	for _, r := range newest {
		if !st.reviewRequestDone(r) {
			open = append(open, r)
		}
	}
	if len(open) == 0 {
		return
	}
	sort.Slice(open, func(i, j int) bool {
		if open[i].Forge != open[j].Forge {
			return open[i].Forge < open[j].Forge
		}
		return open[i].PR < open[j].PR
	})
	fmt.Fprintf(b, "Review requests: %d\n", len(open))
	for _, r := range open {
		sha := r.SHA
		if len(sha) > 7 {
			sha = sha[:7]
		}
		who := cmp.Or(r.Agent, "unnamed reviewer")
		if r.Model != "" {
			who += " (" + r.Model
			if r.Effort != "" {
				who += ", " + r.Effort
			}
			who += ")"
		}
		line := fmt.Sprintf("  - %s #%d at %s, %s, %s from %s, launch %s", cmp.Or(r.Forge, "unknown forge"), r.PR, cmp.Or(sha, "unknown commit"),
			who, formatHandoffRelativeAge(r.At), cmp.Or(r.Requester, "unknown branch"), cmp.Or(r.Launch, "unknown"))
		if r.ReviewerSession != "" {
			line += " to session " + r.ReviewerSession
		}
		fmt.Fprintln(b, line)
	}
}

// worktreeCache is the part of another worktree's .ateam/state.json pickup reads.
type worktreeCache struct {
	Handoffs       map[string]*Handoff `json:"handoffs"`
	LastHandoff    *Handoff            `json:"last_handoff"`
	ReviewRequests []ReviewRequest     `json:"review_requests"`
}

// readWorktreeCache reads a linked worktree's cache once; the current checkout and a missing file yield nil, nil.
func readWorktreeCache(st *State, wt Worktree) (*worktreeCache, error) {
	path := strings.TrimSpace(wt.Path)
	// A branch is checked out in at most one worktree, so this one is the current checkout.
	if path == "" || (wt.Branch != "" && wt.Branch == st.Git.Branch) {
		return nil, nil
	}
	data, err := os.ReadFile(CacheFilePath(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c worktreeCache
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}
