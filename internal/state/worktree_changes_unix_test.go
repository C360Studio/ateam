//go:build unix

package state

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// spec: openspec/specs/harness/spec.md#Requirement: Approve an OpenSpec change from the board
func TestScanWorktreeChangesPairsShownTextWithItsDigest(t *testing.T) {
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(tmp, "root")
	gitIn(t, tmp, "init", "-q", "-b", "claude/alpha", root)
	gitIn(t, root, "commit", "-q", "--allow-empty", "-m", "init")
	const (
		shown  = "# Alpha\n\nApproved-by:\n\nShown first.\n"
		edited = "# Alpha\n\nApproved-by:\n\nSaved mid-scan.\n"
		design = "# Design\n\nD1.\n"
		// shownDigest is sha256 over "proposal.md <len>\n<shown without Approved-by:>design.md <len>\n<design>", the
		// #272 format, computed with Python hashlib outside Go.
		shownDigest = "fcc1319f0af3"
	)
	writeRepoFile(t, root, "openspec/changes/alpha/proposal.md", shown)
	writeRepoFile(t, root, "openspec/changes/alpha/tasks.md", "## 1. Approval\n\n- [ ] 1.1 Owner approves. Hold: OPEN-Q proposal awaits owner approval\n")
	// design.md is a FIFO only to order the edit: the scan opens it after reading proposal.md, and the writer saves
	// the edited proposal before releasing the design bytes. An ordinary save in that interval does the same.
	fifo := filepath.Join(root, "openspec", "changes", "alpha", "design.md")
	if err := syscall.Mkfifo(fifo, 0o644); err != nil {
		t.Fatal(err)
	}
	saved := make(chan error, 1)
	go func() {
		w, err := os.OpenFile(fifo, os.O_WRONLY, 0) // blocks until the scan opens design.md
		if err != nil {
			saved <- err
			return
		}
		defer w.Close()
		if err := os.WriteFile(filepath.Join(root, "openspec", "changes", "alpha", "proposal.md"), []byte(edited), 0o644); err != nil {
			saved <- err
			return
		}
		_, err = w.WriteString(design)
		saved <- err
	}()

	changes, skipped := ScanWorktreeChanges(context.Background(), root)
	select {
	case err := <-saved:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the scan never opened design.md, so the mid-scan edit did not happen")
	}
	if len(changes) != 1 || len(skipped) != 0 {
		t.Fatalf("changes = %+v, skipped = %q; want alpha alone", changes, skipped)
	}
	ch := changes[0]
	if ch.Proposal != shown || ch.Approval.Current != shownDigest {
		t.Errorf("shown text %q with digest %s; want %q with its digest %s", ch.Proposal, ch.Approval.Current, shown, shownDigest)
	}
}
