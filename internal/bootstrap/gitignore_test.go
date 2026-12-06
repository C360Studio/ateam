package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spec: openspec/specs/harness/spec.md#Requirement: Agent initialization and configuration parity
func TestEnsureGitignoreMatchesWholeLines(t *testing.T) {
	// #615: a comment or a longer path naming an entry suppressed it, so
	// .worktrees/ checkouts were never ignored.
	dir := t.TempDir()
	start := "# keep .worktrees/ local\nbuild/.ateam/\n  .enjoy-logs/  \n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(start), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ensureGitignore(dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if want := start + ".ateam/\n.worktrees/\n"; string(got) != want {
		t.Fatalf(".gitignore = %q, want %q: only a trimmed whole line counts as present", got, want)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Agent initialization and configuration parity
func TestEnsureGitignoreReadErrorFailsWithoutWriting(t *testing.T) {
	// A .gitignore that exists but cannot be read must not be rewritten from empty.
	dir := t.TempDir()
	p := filepath.Join(dir, ".gitignore")
	if err := os.Mkdir(p, 0o755); err != nil {
		t.Fatal(err)
	}
	err := ensureGitignore(dir)
	if err == nil || !strings.Contains(err.Error(), "read .gitignore") {
		t.Fatalf("ensureGitignore = %v, want a read .gitignore error", err)
	}
	if fi, statErr := os.Stat(p); statErr != nil || !fi.IsDir() {
		t.Fatalf(".gitignore changed after a read error: %v %v", fi, statErr)
	}
}
