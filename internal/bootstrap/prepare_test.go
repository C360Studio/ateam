package bootstrap

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spec: harness / Prepare skill
// spec: harness / Adopter skills and adapter aliases
func TestInitShipsPrepareAsCanonical(t *testing.T) {
	dir := t.TempDir()
	if _, err := InitRepo(context.Background(), dir, Options{}); err != nil {
		t.Fatalf("InitRepo: %v", err)
	}
	for _, rel := range []string{
		".agents/skills/prepare/SKILL.md",
		".claude/skills/prepare/SKILL.md",
		".gemini/commands/prepare.toml",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("InitRepo did not write %s: %v", rel, err)
		}
	}
	// The template is the file this repository dogfoods, not a paraphrase of it.
	rel := filepath.Join(".agents", "skills", "prepare", "SKILL.md")
	shipped, _ := os.ReadFile(filepath.Join(dir, rel))
	repo, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatal(err)
	}
	if string(shipped) != string(repo) {
		t.Fatalf("shipped %s differs from the repository file", rel)
	}
	// Literals from the approved design (prepare-skill-564, D2 and D3) and the Requirement's last step.
	for _, s := range []string{
		"write nothing to the forge yet",
		"approves all of it with a yes",
		"Sequence written by <agent> <YYYY-MM-DD> on the owner's approval.",
		"`Owner decision <YYYY-MM-DD> (recorded by <agent> on the owner's approval): <what changed>`",
		"`ateam state next --milestone '<title>'` for each prepared milestone",
		"two to four choices, one marked recommended",
		// #601: readiness is announced only when every check passes, else the blockers are named.
		"`/coordinate` can start only when `main`'s latest CI run is green",
		"otherwise name each remaining blocker",
	} {
		if !strings.Contains(string(shipped), s) {
			t.Fatalf("prepare skill lacks %q", s)
		}
	}
	if v := CheckParity(dir); len(v) != 0 {
		t.Fatalf("fresh init has violations: %v", v)
	}
	if adopter, _ := SkillInventory(dir); len(adopter) != 0 {
		t.Fatalf("prepare listed as adopter skill: %v", adopter)
	}

	// doctor treats prepare as canonical: dropping either marker or the generic file is a violation.
	p := filepath.Join(dir, rel)
	for _, marker := range []string{"ateam state queue-check", "Owner decision"} {
		if err := os.WriteFile(p, []byte(strings.ReplaceAll(string(shipped), marker, "x")), 0o644); err != nil {
			t.Fatal(err)
		}
		requireViolation(t, CheckParity(dir), ".agents/skills/prepare/SKILL.md", marker)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	requireViolation(t, CheckParity(dir), ".agents/skills/prepare/SKILL.md: missing canonical skill")
}
