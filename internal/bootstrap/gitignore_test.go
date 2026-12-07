package bootstrap

import (
	"context"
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
	if _, err := ensureGitignore(dir); err != nil {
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
	_, err := ensureGitignore(dir)
	if err == nil || !strings.Contains(err.Error(), "read .gitignore") {
		t.Fatalf("ensureGitignore = %v, want a read .gitignore error", err)
	}
	if fi, statErr := os.Stat(p); statErr != nil || !fi.IsDir() {
		t.Fatalf(".gitignore changed after a read error: %v %v", fi, statErr)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Agent initialization and configuration parity
func TestEnsureGitignoreNeverWritesThroughSymlink(t *testing.T) {
	// #671: os.WriteFile followed a symlinked .gitignore and rewrote a target
	// that may be shared outside the repository, or created a dangling link's target.
	shared := "node_modules/\n.ateam/\n"
	cases := []struct {
		name        string
		target      string // "" leaves the link dangling
		wantWarning string // "" means no warning
	}{
		{name: "live link missing entries", target: shared, wantWarning: "add these lines yourself: .worktrees/ .enjoy-logs/"},
		{name: "dangling link", wantWarning: "add these lines yourself: .ateam/ .worktrees/ .enjoy-logs/"},
		{name: "live link with every entry", target: ".ateam/\n.worktrees/\n.enjoy-logs/\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(t.TempDir(), "shared.gitignore")
			if tc.target != "" {
				if err := os.WriteFile(target, []byte(tc.target), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			link := filepath.Join(dir, ".gitignore")
			if err := os.Symlink(target, link); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			warning, err := ensureGitignore(dir)
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(target)
			if tc.target == "" {
				if !os.IsNotExist(err) {
					t.Fatalf("dangling link's target was created: %q %v", got, err)
				}
			} else if err != nil || string(got) != tc.target {
				t.Fatalf("link target = %q (%v), want its bytes unchanged %q", got, err, tc.target)
			}
			if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Fatalf(".gitignore is no longer a symbolic link: %v %v", fi, err)
			}
			if tc.wantWarning == "" && warning != "" {
				t.Fatalf("warning = %q, want none: the link already has every entry", warning)
			}
			if !strings.Contains(warning, tc.wantWarning) {
				t.Fatalf("warning = %q, want it to contain %q", warning, tc.wantWarning)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Agent initialization and configuration parity
func TestInitRepoReportsSymlinkedGitignoreWarning(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(t.TempDir(), "shared.gitignore")
	if err := os.WriteFile(target, []byte("node_modules/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, ".gitignore")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	res, err := InitRepo(context.Background(), root, Options{})
	if err != nil {
		t.Fatalf("InitRepo = %v, want success with a warning", err)
	}
	want := ".gitignore is a symbolic link, so init left it and its target unchanged; add these lines yourself: .ateam/ .worktrees/ .enjoy-logs/"
	if len(res.Warnings) != 1 || res.Warnings[0] != want {
		t.Fatalf("Warnings = %q, want [%q]", res.Warnings, want)
	}
	if got, _ := os.ReadFile(target); string(got) != "node_modules/\n" {
		t.Fatalf("shared target = %q, want it unchanged", got)
	}
}
