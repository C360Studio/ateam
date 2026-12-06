package bootstrap

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spec: harness / Shared computed next issue
func TestPickupAndHandoffTakeNextFromAteam(t *testing.T) {
	// Both the generated skills and this repository's copies must send "next" to the command, so no session carries
	// its own order in a handoff (#418).
	repoRoot := filepath.Join("..", "..")
	for _, name := range []string{"pickup", "handoff"} {
		repoCopy, err := os.ReadFile(filepath.Join(repoRoot, ".agents", "skills", name, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		for where, text := range map[string]string{"template": canonicalSkillBodies[name], "repository": string(repoCopy)} {
			if !strings.Contains(text, "`ateam state next`") {
				t.Errorf("%s %s skill does not name `ateam state next`", where, name)
			}
		}
	}
	if !strings.Contains(canonicalSkillBodies["handoff"], "milestone order lives in the forge") {
		t.Error("handoff template Goal still invites an order")
	}
}

// spec: harness / Queue health checks
func TestPreflightNamesQueueCheck(t *testing.T) {
	// The owner asked for the queue findings at preflight (#418 comment, 2026-11-26), so both copies name the command.
	repoCopy, err := os.ReadFile(filepath.Join("..", "..", ".agents", "skills", "preflight", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	for where, text := range map[string]string{"template": canonicalSkillBodies["preflight"], "repository": string(repoCopy)} {
		if !strings.Contains(text, "`ateam state queue-check`") || !strings.Contains(text, "handoff") {
			t.Errorf("%s preflight skill does not name `ateam state queue-check` before a handoff", where)
		}
	}
}

// spec: harness / Adopter skills and adapter aliases
// spec: harness / Durable shared state and five-field handoff
func TestInitShipsHandoffPickupAndAgentsGates(t *testing.T) {
	// The handoff and pickup skills ship as this repository's files, so the worktree "dir" instruction (#548) reaches
	// adopters (#614). Richer here on purpose, so not compared: AGENTS.md, .agents/README.md, .agents/rules-index.md,
	// .agents/protocol.md and the ponytail and preflight skills, which carry this repository's Go/Svelte gates,
	// commands and enforcement paths.
	dir := t.TempDir()
	if _, err := InitRepo(context.Background(), dir, Options{}); err != nil {
		t.Fatalf("InitRepo: %v", err)
	}
	read := func(root, rel string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, rel := range []string{".agents/skills/handoff/SKILL.md", ".agents/skills/pickup/SKILL.md"} {
		shipped := read(dir, rel)
		if shipped != read(repoRoot(t), rel) {
			t.Errorf("shipped %s differs from the repository file", rel)
		}
		if !strings.Contains(shipped, "\"dir\": \"<worktree root>\"") {
			t.Errorf("shipped %s lacks the worktree dir instruction", rel)
		}
	}
	// The shipped protocol says AGENTS.md inlines the four gates, and the shipped reviewer contract blocks on its
	// never-cut clause.
	if !strings.Contains(read(dir, ".agents/protocol.md"), "inline the four workflow gates") {
		t.Fatal("shipped protocol no longer claims the inline gates; drop this check with that claim")
	}
	agents := read(dir, "AGENTS.md")
	for _, s := range []string{
		"Never cut: validation at trust boundaries",
		"## Four inline workflow gates",
		"- **Clarify:**", "- **Claim:**", "- **Merge (Definition of Done):**", "- **Close:**",
	} {
		if !strings.Contains(agents, s) {
			t.Errorf("shipped AGENTS.md lacks %q", s)
		}
	}
	if !strings.Contains(read(dir, ".agents/contracts/reviewer.md"), "never-cut") {
		t.Error("shipped reviewer contract no longer cites the never-cut clause")
	}
	if v := CheckParity(dir); len(v) != 0 {
		t.Fatalf("fresh init has violations: %v", v)
	}
}
