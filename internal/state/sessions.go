package state

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
)

// WorktreeSession is one worktree's session facts for the board (#273): its writer lease, its handoffs with
// staleness reasons, and an advisory prune verdict. It is computed per request and never stored in the cache.
type WorktreeSession struct {
	Path   string       `json:"path"`
	Branch string       `json:"branch"`
	Lease  WriterStatus `json:"lease"`
	// LeasePlace is leaseElsewhere's reason the lease's PID means nothing here ("other host"), kept beside
	// Lease because classifyWriterLease reports an expired lease from elsewhere as "past ttl" without it.
	LeasePlace string           `json:"lease_place,omitempty"`
	Handoffs   []SessionHandoff `json:"handoffs,omitempty"`
	// HandoffError is set when the worktree's cache cannot be read, so the board never shows "no handoff".
	HandoffError string `json:"handoff_error,omitempty"`
	// PRStatus is the forge label pickup prints, with "(cache <age>)" when the forge cache is stale.
	PRStatus string       `json:"pr_status"`
	Prune    SessionPrune `json:"prune"`
	// GateFiles are the gate files the open PR on this branch changes at the forge's head, GateHead that head;
	// GateFilesUnknown says they could not be read there, which never means none (#741 D3). All three stay empty
	// when the branch has no open PR.
	GateFiles        []string `json:"gate_files,omitempty"`
	GateHead         string   `json:"gate_head,omitempty"`
	GateFilesUnknown bool     `json:"gate_files_unknown,omitempty"`
}

// SessionHandoff is one handoff slot with the staleness reasons pickup judges at the worktree's head.
type SessionHandoff struct {
	Key string `json:"key"`
	Handoff
	StaleReasons []string `json:"stale_reasons,omitempty"`
}

// SessionPrune is PruneVerdict judged for the worktree's owning agent from the selected checkout (#273 D3).
type SessionPrune struct {
	Owner     string `json:"owner,omitempty"`
	Candidate bool   `json:"candidate"`
	Reason    string `json:"reason"`
	// Checkout is the selected checkout the verdict was judged from; Command is meant to be run there.
	Checkout string `json:"checkout"`
	Command  string `json:"command,omitempty"`
}

// WorktreeSessions returns the session facts of every worktree in st, judged from the checkout at currentPath
// in st's effective session. It reads each linked worktree's lease and cache, so it stays off the hook path.
func WorktreeSessions(ctx context.Context, st *State, currentPath string) []WorktreeSession {
	if st == nil {
		return nil
	}
	out := make([]WorktreeSession, 0, len(st.Git.Worktrees))
	for _, wt := range st.Git.Worktrees {
		branch := strings.TrimSpace(wt.Branch)
		s := WorktreeSession{Path: wt.Path, Branch: branch, Lease: ReadWriterStatus(wt.Path)}
		if s.Lease.WriterLease != nil {
			s.LeasePlace = leaseElsewhere(s.Lease.WriterLease)
		}
		s.Handoffs, s.HandoffError = st.sessionHandoffs(wt, currentPath)
		s.PRStatus, _ = st.worktreePRStatusAndAge(wt)
		owner := worktreeOwner(wt)
		candidate, reason := st.PruneVerdict(wt, owner, currentPath, false)
		s.Prune = SessionPrune{Owner: owner, Candidate: candidate, Reason: reason, Checkout: currentPath}
		if owner != "" {
			s.Prune.Command = "ateam state prune --agent " + owner + " --dry-run"
		}
		if pr := openPRCard(st.Cards, branch); pr != nil {
			s.GateHead = pr.HeadSHA
			files, known := prGateFiles(ctx, wt.Path, st.Git.DefaultRemoteRef, pr.HeadSHA)
			s.GateFiles, s.GateFilesUnknown = files, !known
		}
		out = append(out, s)
	}
	return out
}

// openPRCard returns the open forge PR card on branch, nil when there is none or branch is empty.
func openPRCard(cards []BoardCard, branch string) *BoardCard {
	if branch == "" {
		return nil
	}
	for i := range cards {
		c := &cards[i]
		if c.Type == "pr" && c.Branch == branch && !c.Merged && c.Column != "done" {
			return c
		}
	}
	return nil
}

// worktreeOwner is the agent prune treats as wt's owner: the branch prefix, or a review checkout's prefix.
func worktreeOwner(wt Worktree) string {
	if owner := inferAgentFromBranch(strings.TrimSpace(wt.Branch)); owner != "" {
		return owner
	}
	if m := reviewCheckoutRe.FindStringSubmatch(filepath.Base(wt.Path)); m != nil {
		return m[1]
	}
	return ""
}

// sessionHandoffs returns the slots recorded for wt, sorted by key. The selected checkout's slots come from st;
// a linked worktree's come from its own cache, read without st's slots so a key both hold is not suppressed.
// Within one worktree, a key held by both sources keeps the newer copy. A slot key such as "codex@HEAD" names
// a slot inside one checkout's cache, never the same handoff across two detached worktrees.
func (st *State) sessionHandoffs(wt Worktree, currentPath string) ([]SessionHandoff, string) {
	branch := strings.TrimSpace(wt.Branch)
	detached := branch == "" || branch == "HEAD" || branch == "detached"
	selected := samePath(wt.Path, currentPath)
	slots := map[string]*Handoff{}
	keep := func(key string, h *Handoff) {
		if h == nil {
			return
		}
		if old := slots[key]; old == nil || h.UpdatedAt.After(old.UpdatedAt) {
			slots[key] = h
		}
	}
	// A detached checkout records its handoffs on "HEAD", so only the selected checkout's own detached slots
	// in st belong to it.
	for key, h := range st.Handoffs {
		if h == nil {
			continue
		}
		hb := strings.TrimSpace(h.Branch)
		if (!detached && hb == branch) || (detached && selected && (hb == "" || hb == "HEAD")) {
			keep(key, h)
		}
	}
	errText := ""
	if !selected {
		read := wt
		if detached {
			read.Branch = ""
		}
		own, err := readWorktreeHandoffSlots(&State{Git: st.Git}, read)
		if err != nil {
			errText = "handoff cache unreadable: " + err.Error()
		}
		for key, h := range own {
			keep(key, h)
		}
	}
	keys := make([]string, 0, len(slots))
	for key := range slots {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]SessionHandoff, 0, len(keys))
	for _, key := range keys {
		h := slots[key]
		out = append(out, SessionHandoff{
			Key:          key,
			Handoff:      *h,
			StaleReasons: st.handoffStaleReasonsAt(h, strings.TrimSpace(h.Branch), strings.TrimSpace(wt.Head)),
		})
	}
	return out, errText
}
