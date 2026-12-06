package bootstrap

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spec: harness / Clean-up skill
// spec: harness / Adopter skills and adapter aliases
func TestInitShipsCleanupAsCanonical(t *testing.T) {
	dir := t.TempDir()
	if _, err := InitRepo(context.Background(), dir, Options{}); err != nil {
		t.Fatalf("InitRepo: %v", err)
	}
	for _, rel := range []string{
		".agents/skills/cleanup/SKILL.md",
		".claude/skills/cleanup/SKILL.md",
		".gemini/commands/cleanup.toml",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("InitRepo did not write %s: %v", rel, err)
		}
	}
	// The template is the file this repository dogfoods, not a paraphrase of it.
	rel := filepath.Join(".agents", "skills", "cleanup", "SKILL.md")
	shipped, _ := os.ReadFile(filepath.Join(dir, rel))
	repo, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatal(err)
	}
	if string(shipped) != string(repo) {
		t.Fatalf("shipped %s differs from the repository file", rel)
	}
	// Literals from the approved design (cleanup-skill-620, D2-D4) and the Requirement.
	for _, s := range []string{
		"`ateam state prune --dry-run --force --agent <agent>`",
		"run the command after each `approve: ` label verbatim from the repository root, quotes included",
		"Never run `git worktree remove`, `git branch -D`, `git push --delete`",
		"do not retry it, rephrase it or remove anything another way",
		"`! <command>`",
		"Removal deletes each worktree's records, so read them first.",
		"Call a session `ended` only when `state` is `stale` with reason `pid exited`; call every other one `unverified`",
		"close none yourself",
		"Do not ask item by item.",
	} {
		if !strings.Contains(string(shipped), s) {
			t.Fatalf("cleanup skill lacks %q", s)
		}
	}
	if v := CheckParity(dir); len(v) != 0 {
		t.Fatalf("fresh init has violations: %v", v)
	}
	if adopter, _ := SkillInventory(dir); len(adopter) != 0 {
		t.Fatalf("cleanup listed as adopter skill: %v", adopter)
	}

	// doctor treats cleanup as canonical: dropping either marker or the generic file is a violation.
	p := filepath.Join(dir, rel)
	for _, marker := range []string{"ateam state prune --dry-run", "ateam state writer --json"} {
		if err := os.WriteFile(p, []byte(strings.ReplaceAll(string(shipped), marker, "x")), 0o644); err != nil {
			t.Fatal(err)
		}
		requireViolation(t, CheckParity(dir), ".agents/skills/cleanup/SKILL.md", marker)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	requireViolation(t, CheckParity(dir), ".agents/skills/cleanup/SKILL.md: missing canonical skill")
}
