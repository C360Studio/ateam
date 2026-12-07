package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c360studio/ateam/internal/state"
)

// spec: harness / Prefix-clean coordinator invocations
func TestDirFlagRejectsBadFolderBeforeRunning(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	file := filepath.Join(cwd, "a-file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(cwd, "missing")
	for _, tc := range []struct {
		args       []string
		wantStderr string
	}{
		{[]string{"-C"}, "ateam: -C needs a directory"},
		{[]string{"-C", ""}, "ateam: -C needs a directory"},
		{[]string{"-C", missing, "state", "mode", "off"}, "ateam: -C " + missing + ": not a directory"},
		{[]string{"-C", file, "state", "mode", "off"}, "ateam: -C " + file + ": not a directory"},
	} {
		code, stderr := captureStderr(t, func() int { return run(tc.args) })
		if code != 2 || !strings.Contains(stderr, tc.wantStderr) {
			t.Errorf("run(%q) = %d, stderr %q; want 2 and %q", tc.args, code, stderr, tc.wantStderr)
		}
	}
	// No command ran: nothing wrote a cache in the shell's folder.
	if _, err := os.Stat(filepath.Join(cwd, ".ateam")); !os.IsNotExist(err) {
		t.Fatalf("a rejected -C wrote .ateam in the shell's folder (stat err %v)", err)
	}
}

// spec: harness / Prefix-clean coordinator invocations
func TestDirFlagActsOnLinkedWorktree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	main := t.TempDir()
	wt := filepath.Join(t.TempDir(), "wt")
	for _, args := range [][]string{
		{"-C", main, "init", "-q", "-b", "main"},
		{"-C", main, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "init"},
		{"-C", main, "worktree", "add", "-q", "-b", "claude/x", wt},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	shell := t.TempDir()
	t.Chdir(shell)
	code, _ := captureStdout(t, func() int { return run([]string{"-C", wt, "state", "mode", "off"}) })
	if code != 0 {
		t.Fatalf("ateam -C <worktree> state mode off = %d, want 0", code)
	}
	st, err := state.Load(wt)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode != state.ModeOff {
		t.Fatalf("worktree cache mode = %q, want off", st.Mode)
	}
	for _, other := range []string{main, shell} {
		if _, err := os.Stat(filepath.Join(other, ".ateam", "state.json")); !os.IsNotExist(err) {
			t.Errorf("-C <worktree> wrote a cache in %s (stat err %v)", other, err)
		}
	}
}
