package state

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// reviewCheckoutRe matches the directory review-pr creates for a detached review checkout (<agent>-review-pr-<n>[-suffix]).
var reviewCheckoutRe = regexp.MustCompile(`^(claude|codex|gemini|agy)-review-pr-([1-9][0-9]*)(?:-[A-Za-z0-9]+)?$`)

// pruneHandoffWindow is how long a handoff recorded for a finished worktree's branch keeps prune away from it (#263).
const pruneHandoffWindow = 30 * time.Minute

// PruneVerdict reports whether `ateam state prune` run as agent would remove wt, and why (#229).
// It reads only cached state and, for a finished branch worktree, that worktree's writer lease and state
// cache, so pickup can call it inside the session-start budget. currentPath, when set, names the caller's
// checkout, which is never removed. force lifts only the coordinator rule, the 30-minute handoff window and
// the TTL of a lease whose process is proven exited (#263, #620).
func (st *State) PruneVerdict(wt Worktree, agent, currentPath string, force bool) (bool, string) {
	remove, _, reason := st.pruneVerdict(wt, agent, currentPath, force)
	return remove, reason
}

// pruneVerdict is PruneVerdict that also reports whether the removal needed one of force's overrides.
func (st *State) pruneVerdict(wt Worktree, agent, currentPath string, force bool) (remove, forced bool, reason string) {
	branch := strings.TrimSpace(wt.Branch)
	detached := branch == "" || branch == "detached" || branch == "HEAD"
	label := st.WorktreePRStatus(wt)
	if st.isDefaultBranch(branch) {
		return false, false, label
	}
	if (currentPath != "" && samePath(wt.Path, currentPath)) ||
		(!detached && branch == strings.TrimSpace(st.Git.Branch)) {
		return false, false, "current checkout"
	}
	// git lists the main working tree first, and git worktree remove refuses it (#461).
	if len(st.Git.Worktrees) > 0 && samePath(wt.Path, st.Git.Worktrees[0].Path) {
		return false, false, "main working tree"
	}
	owner := inferAgentFromBranch(branch)
	reviewPR := 0
	if detached {
		m := reviewCheckoutRe.FindStringSubmatch(filepath.Base(wt.Path))
		if m == nil {
			return false, false, label
		}
		owner = m[1]
		reviewPR, _ = strconv.Atoi(m[2])
	}
	if owner == "" {
		return false, false, "no agent prefix (host-created branch)"
	}
	if agent = strings.ToLower(strings.TrimSpace(agent)); owner != agent {
		return false, false, "owned by " + owner
	}
	if wt.Dirty == nil {
		return false, false, "dirty state unknown"
	}
	if *wt.Dirty {
		return false, false, "dirty"
	}
	if detached {
		// The number alone can name PRs on two forges, and a review may have checked out an older head of a
		// PR that is still open, so any open PR with this number keeps the checkout. A head that is no closed
		// PR's head may hold unpushed review work.
		headMatched := false
		for _, c := range st.Cards {
			if !isPRCard(c) || cardPRNumber(c) != reviewPR {
				continue
			}
			if c.Column != "done" {
				return false, false, fmt.Sprintf("review of open PR #%d", reviewPR)
			}
			if c.HeadSHA != "" && SameCommitSHA(c.HeadSHA, wt.Head) {
				headMatched = true
			}
		}
		if !headMatched {
			return false, false, fmt.Sprintf("head is not PR #%d's head in the forge cache", reviewPR)
		}
		why, forced := st.occupiedBy(wt, force)
		if why != "" {
			return false, false, why
		}
		return true, forced, fmt.Sprintf("review of closed PR #%d", reviewPR)
	}
	if strings.HasPrefix(label, "merged via ") || label == "merged (ancestor of main)" {
		// The coordinator contract's worktree has no PR and no commits of its own, so it reads merged as soon as
		// main moves past its head, while its run may still wait hours on a developer or the owner (#445).
		coordinator := strings.EqualFold(branch, owner+"/coordinator")
		if coordinator && !force {
			return false, false, "coordinator worktree; pass --force once the run has ended"
		}
		why, forced := st.occupiedBy(wt, force)
		if why != "" {
			return false, false, why
		}
		return true, forced || coordinator, label
	}
	return false, false, label
}

// occupiedBy names why another session's records keep wt, or returns "" (#263, #620). Every session of one
// agent shares its branch prefix, so ownership alone cannot tell them apart. A writer lease from another session
// lets wt go only when classifyWriterLease proves its process exited in this host and PID namespace; any other
// lease (live, unknown, or stale past its TTL somewhere a PID check means nothing) keeps it, because removing a
// running session's checkout loses its work. Without force, a proven-exited lease seen within writerLeaseTTL
// and a handoff for wt's branch in wt's own cache under pruneHandoffWindow also keep it; force lifts those two
// and reports that it did. An unreadable lease or cache keeps wt either way. The caller's own session never
// counts; when the caller's session is unknown, every lease and handoff does.
func (st *State) occupiedBy(wt Worktree, force bool) (why string, forced bool) {
	caller := st.effectiveSessionID()
	other := func(session string) bool {
		session = strings.TrimSpace(session)
		return caller == "" || session != caller
	}
	name := func(session string) string {
		if session = strings.TrimSpace(session); session != "" {
			return "session " + session
		}
		return "an unknown session"
	}
	lease, err := ReadWriterLease(wt.Path)
	if err != nil {
		return "writer lease unreadable: " + err.Error(), false
	}
	if lease != nil && other(lease.SessionID) {
		state, reason := classifyWriterLease(lease)
		if state != WriterStateStale || reason != "pid exited" {
			if reason == "" {
				reason = "pid alive within ttl"
			}
			return fmt.Sprintf("lease %s (%s); session unverified", state, reason), false
		}
		if time.Since(lease.LastSeen) < writerLeaseTTL {
			if !force {
				return fmt.Sprintf("%s holds the lease (%s)", name(lease.SessionID), formatHandoffRelativeAge(lease.LastSeen)), false
			}
			forced = true
		}
	}
	var newest *Handoff
	consider := func(h *Handoff) {
		if h == nil || h.UpdatedAt.IsZero() || time.Since(h.UpdatedAt) >= pruneHandoffWindow || !other(h.SessionID) {
			return
		}
		if newest == nil || h.UpdatedAt.After(newest.UpdatedAt) {
			newest = h
		}
	}
	// worktreeHandoffSlots skips slots this cache also holds, for display; an empty Handoffs map reads them all.
	slots, err := readWorktreeHandoffSlots(&State{Git: st.Git}, wt)
	if err != nil {
		return "handoff cache unreadable: " + err.Error(), false
	}
	for _, h := range slots {
		consider(h)
	}
	if newest != nil {
		if !force {
			return fmt.Sprintf("%s handed off %s; prune after 30m or pass --force", name(newest.SessionID), formatHandoffRelativeAge(newest.UpdatedAt)), false
		}
		forced = true
	}
	return "", forced
}

func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	resolve := func(p string) string {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return r
		}
		return filepath.Clean(p)
	}
	return resolve(a) == resolve(b)
}

// Prune removes each linked worktree PruneVerdict clears for agent, with its local branch and, when the
// remote branch still points at the local head, its origin branch. Every other linked worktree is listed
// with the reason it was kept. force lifts only PruneVerdict's three overrides. When only is non-nil, it maps
// each worktree name an approved preview listed to the head it showed, and nothing else is removed, so a
// worktree that became removable or moved since the preview waits for a new one (#620). A dry run ends with
// the approve: line naming what it would remove. It reports whether any git step failed.
func Prune(ctx context.Context, root string, st *State, agent string, dryRun, force bool, only map[string]string, w io.Writer) (failed bool) {
	if st != nil && strings.TrimSpace(st.BoardSyncError) != "" {
		syncedDisplay := "never"
		if activeSync := st.SyncedAtFor(st.Forge); !activeSync.IsZero() {
			syncedDisplay = activeSync.UTC().Format(time.RFC3339)
		}
		fmt.Fprintf(w, "WARNING: Forge board sync failed (serving cached board, synced=%s): %s\n", syncedDisplay, strings.TrimSpace(st.BoardSyncError))
	}
	var approve []string
	defer func() { writeApproveLine(w, agent, force, approve) }()
	for _, wt := range st.Git.Worktrees {
		branch := strings.TrimSpace(wt.Branch)
		name := branch
		if name == "" || name == "detached" || name == "HEAD" {
			branch, name = "", filepath.Base(wt.Path)
		}
		remove, forced, reason := st.pruneVerdict(wt, agent, root, force)
		approved, keep := "", reason
		if remove {
			var err error
			if approved, keep, err = st.approvedHead(ctx, root, wt, branch, name, only); err != nil {
				fmt.Fprintf(w, "failed %s: cannot resolve head %s\n", name, wt.Head)
				failed = true
				continue
			}
		}
		if !remove || keep != "" {
			fmt.Fprintf(w, "kept %s: %s\n", name, keep)
			continue
		}
		verb := "remove"
		if forced {
			verb = "remove (forced)"
		}
		if dryRun {
			fmt.Fprintf(w, "would %s %s: %s\n", verb, name, reason)
			approve = append(approve, name+"@"+approved)
			continue
		}
		// A detached checkout's commits are reachable only from its own HEAD, which removal discards. Pin it to
		// a branch first: a commit landing after the checks below then advances the pin, and the pin's
		// expected-value delete keeps it.
		wantRef := "refs/heads/" + branch
		if branch == "" {
			wantRef = "refs/heads/ateam-prune/" + name
			if out, err := gitCombined(ctx, wt.Path, "switch", "-q", "-c", strings.TrimPrefix(wantRef, "refs/heads/")); err != nil {
				fmt.Fprintf(w, "failed %s: git switch -c: %s\n", name, out)
				failed = true
				continue
			}
		}
		// A commit made since the refresh leaves the tree clean, which git worktree remove would accept.
		liveHead, _ := gitCombined(ctx, wt.Path, "rev-parse", "HEAD")
		liveRef, _ := gitCombined(ctx, wt.Path, "symbolic-ref", "-q", "HEAD")
		if liveHead != approved || liveRef != wantRef {
			fmt.Fprintf(w, "kept %s: moved since refresh\n", name)
			continue
		}
		// No --force: git refuses a worktree that gained changes or untracked files since the refresh.
		if out, err := gitCombined(ctx, root, "worktree", "remove", wt.Path); err != nil {
			fmt.Fprintf(w, "failed %s: git worktree remove: %s\n", name, out)
			failed = true
			continue
		}
		// Delete the branch only while it still points at the approved head; squash merges rule out git branch -d.
		if out, err := gitCombined(ctx, root, "update-ref", "-d", wantRef, approved); err != nil {
			cur, revErr := gitCombined(ctx, root, "rev-parse", "--verify", "--quiet", wantRef)
			if revErr != nil || cur == approved {
				fmt.Fprintf(w, "failed %s: worktree removed; git update-ref -d %s: %s\n", name, wantRef, out)
				failed = true
				continue
			}
			fmt.Fprintf(w, "removed %s: %s; kept branch %s, which moved since refresh\n", name, reason, strings.TrimPrefix(wantRef, "refs/heads/"))
			continue
		}
		if branch == "" {
			fmt.Fprintf(w, "removed %s: %s\n", name, reason)
			continue
		}
		remoteHead := func() (string, error) {
			out, err := gitCombined(ctx, root, "ls-remote", "origin", wantRef)
			sha, _, _ := strings.Cut(out, "\t")
			if err != nil {
				return out, err
			}
			return sha, nil
		}
		remote, err := remoteHead()
		switch {
		case err != nil:
			fmt.Fprintf(w, "failed %s: worktree and branch removed; git ls-remote: %s\n", name, remote)
			failed = true
		case remote == "":
			fmt.Fprintf(w, "removed %s: %s; no remote branch\n", name, reason)
		case remote != approved:
			fmt.Fprintf(w, "removed %s: %s; kept origin/%s, which moved to %.7s\n", name, reason, branch, remote)
		default:
			// The lease makes the server refuse the delete if the branch moved after ls-remote.
			out, err := gitCombined(ctx, root, "push", "--force-with-lease="+wantRef+":"+approved, "origin", ":"+wantRef)
			if err == nil {
				fmt.Fprintf(w, "removed %s: %s; deleted origin/%s\n", name, reason, branch)
				continue
			}
			if now, lsErr := remoteHead(); lsErr == nil && now != "" && now != approved {
				fmt.Fprintf(w, "removed %s: %s; kept origin/%s, which moved to %.7s\n", name, reason, branch, now)
				continue
			}
			fmt.Fprintf(w, "failed %s: worktree and branch removed; git push --delete: %s\n", name, out)
			failed = true
		}
	}
	return failed
}

// mergedAt reports whether a PR card that counts now was merged at exactly head, a full commit ID. A part of it, which
// is enough for a label, proves nothing: the forge's answer is not checked for its length.
func (st *State) mergedAt(wt Worktree, head string) bool {
	cards, _ := st.branchPRCardsForWorktree(wt)
	return slices.ContainsFunc(cards, func(c BoardCard) bool {
		return c.Merged && strings.EqualFold(strings.TrimSpace(c.HeadSHA), head)
	})
}

// closedReviewAt reports whether a closed PR card with number reviewPR has HeadSHA equal to exactly head,
// a full commit ID. SameCommitSHA in pruneVerdict accepts prefixes, so approvedHead re-checks the full ID.
func (st *State) closedReviewAt(reviewPR int, head string) bool {
	return slices.ContainsFunc(st.Cards, func(c BoardCard) bool {
		return isPRCard(c) && cardPRNumber(c) == reviewPR && c.Column == "done" && strings.EqualFold(strings.TrimSpace(c.HeadSHA), head)
	})
}

// inLocalDefault asks git whether commit is in the local default branch. No such branch, or a failed read, is no.
func inLocalDefault(ctx context.Context, root, configured, commit string) bool {
	base := localDefaultCommit(ctx, root, configured)
	if base == "" {
		return false
	}
	_, err := gitCombined(ctx, root, "merge-base", "--is-ancestor", commit, base)
	return err == nil
}

// approvedHead resolves wt's abbreviated cached head to the full commit the approve line and --only name, so a
// prefix shared with a later commit cannot pass as the previewed one. With only set, it returns a keep reason for a
// worktree the approved preview did not name or showed at another commit (#620). branch is "" for a detached checkout.
// Otherwise the label rests on counts taken at the last refresh, so git answers again for the commit about to go (#814).
func (st *State) approvedHead(ctx context.Context, root string, wt Worktree, branch, name string, only map[string]string) (head, keep string, err error) {
	if only != nil {
		if _, listed := only[name]; !listed {
			return "", "not in the approved preview", nil
		}
	}
	head, err = gitCombined(ctx, root, "rev-parse", "--verify", "--quiet", wt.Head+"^{commit}")
	if err != nil {
		return "", "", err
	}
	if want, listed := only[name]; listed && !strings.EqualFold(strings.TrimSpace(want), head) {
		return "", "moved since preview", nil
	}
	if branch != "" && !st.mergedAt(wt, head) && !inLocalDefault(ctx, root, st.Git.DefaultBranch, head) {
		return "", "moved since refresh", nil
	}
	if branch == "" {
		if m := reviewCheckoutRe.FindStringSubmatch(filepath.Base(wt.Path)); m != nil {
			reviewPR, _ := strconv.Atoi(m[2])
			if !st.closedReviewAt(reviewPR, head) {
				return "", fmt.Sprintf("head is not PR #%d's head in the forge cache", reviewPR), nil
			}
		}
	}
	return head, "", nil
}

// writeApproveLine prints, after the "approve: " label, the shell command that removes exactly the worktrees a
// dry run listed, at their full heads. The cleanup skill and its host-refusal fallback run that command in a
// shell, and git allows $, backticks, quotes and ; in a branch name, so every dynamic argument is single-quoted:
// unquoted, claude/$(whoami) would run whoami and change the approved name (#620 review).
func writeApproveLine(w io.Writer, agent string, force bool, items []string) {
	if len(items) == 0 {
		return
	}
	line := "approve: ateam state prune --agent " + ShellQuote(agent)
	if force {
		line += " --force"
	}
	for _, item := range items {
		line += " --only " + ShellQuote(item)
	}
	fmt.Fprintln(w, line)
}

// ShellQuote single-quotes s for a POSIX shell, so $, backticks, quotes, separators and spaces stay literal.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func gitCombined(ctx context.Context, dir string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
