package bootstrap

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The benchmark suite and the lab identity were removed (#565): neither the
// generated instructions nor this repository's own copies may name them, and
// init no longer adds a benchmarks/runs/ line to .gitignore.
var retiredPhrases = []string{"ateam bench", "bench:selftest", "experimentation lab", "Benchmark self-tests"}

// spec: harness / Accurate positioning and adoption boundaries
func TestInitWritesNoBenchmarkGate(t *testing.T) {
	dir := t.TempDir()
	result, err := InitRepo(context.Background(), dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Written) < 10 {
		t.Fatalf("InitRepo wrote %d files, want the full instruction set: the scan below would prove nothing", len(result.Written))
	}
	for _, rel := range result.Written {
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		for _, phrase := range retiredPhrases {
			if strings.Contains(string(data), phrase) {
				t.Errorf("generated %s contains %q", rel, phrase)
			}
		}
	}
	for _, rel := range []string{"AGENTS.md", ".agents/rules-index.md", ".agents/protocol.md", ".agents/README.md", ".agents/skills/preflight/SKILL.md", "README.md", "docs/adoption.md"} {
		data, err := os.ReadFile(filepath.Join("..", "..", rel))
		if err != nil {
			t.Fatal(err)
		}
		for _, phrase := range retiredPhrases {
			if strings.Contains(string(data), phrase) {
				t.Errorf("repository %s contains %q", rel, phrase)
			}
		}
	}

	got, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if want := ".ateam/\n.worktrees/\n.enjoy-logs/\n"; string(got) != want {
		t.Fatalf("fresh .gitignore = %q, want %q", got, want)
	}
}

// spec: harness / Accurate positioning and adoption boundaries
func TestInitKeepsExistingBenchmarkRunsIgnore(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("benchmarks/runs/\n.ateam/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureGitignore(dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "benchmarks/runs/\n.ateam/\n.worktrees/\n.enjoy-logs/\n"; string(got) != want {
		t.Fatalf(".gitignore = %q, want %q: an adopter's existing line stays and only missing entries are appended", got, want)
	}
}
