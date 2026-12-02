package state

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// CheckoutRoots returns the main checkout and every linked worktree of root's repository: the candidate
// roots whose .git resolves to root's common git directory. A registration in <commondir>/worktrees names
// a path, not a repository: after the worktree is moved with mv and another repository is created at the
// old path, that path still appears there, and only its current common directory shows it is foreign
// (#534 R1). A bare repository's common directory has no .git and is not a checkout.
func CheckoutRoots(root string) []string {
	var out []string
	for _, r := range mcpCandidateRoots(root) {
		if SameRepository(root, r) {
			out = append(out, r)
		}
	}
	return out
}

// SameRepository reports whether dir's .git currently resolves to the same common git directory as
// root's, comparing symlink-resolved paths. It reads git metadata files only, no subprocess.
func SameRepository(root, dir string) bool {
	want, ok := canonicalCommonDir(root)
	if !ok {
		return false
	}
	got, ok := canonicalCommonDir(dir)
	return ok && got == want
}

func canonicalCommonDir(dir string) (string, bool) {
	cd, ok := GitCommonDir(dir)
	if !ok {
		return "", false
	}
	if resolved, err := filepath.EvalSymlinks(cd); err == nil {
		return resolved, true
	}
	return filepath.Clean(cd), true
}

// ResolveCheckout returns the checkout root of root's repository that dir names; a relative dir is read
// from root. Any other directory, a subdirectory of a checkout included, is an error, so a caller-supplied
// dir cannot point state writes or task runs outside this repository's checkouts (#534).
func ResolveCheckout(root, dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return root, nil
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("dir %q: %w", dir, err)
	}
	for _, r := range CheckoutRoots(root) {
		if got, err := filepath.EvalSymlinks(r); err == nil && got == want {
			return r, nil
		}
	}
	return "", fmt.Errorf("dir %q is not the root of a checkout of this repository (its main checkout or a linked worktree)", dir)
}

// CallerLeaseCheckouts returns the checkouts of root's repository whose writer lease names the caller
// positively (session, hc terminal or client PID, ownsWriterLease) and whose process is alive (#534).
// The 10-minute TTL is not applied: hooks refresh last_seen only at prompt and turn end, so one long
// working turn ages the session's own lease past it, and a handoff at the end of that turn is exactly
// the call that would otherwise land in the wrong checkout unseen.
func CallerLeaseCheckouts(root, callerSessionID string) []string {
	var out []string
	for _, r := range CheckoutRoots(root) {
		wl, err := ReadWriterLease(r)
		if err != nil || wl == nil {
			continue
		}
		untimed := *wl
		untimed.LastSeen = time.Time{}
		if ownsWriterLease(&untimed, callerSessionID) {
			out = append(out, r)
		}
	}
	return out
}
