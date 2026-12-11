package bootstrap

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// adopterWording pins the rules from an adopter's review (#400, #398) and the
// Close rule's archive after approval (#412). The
// expected sentences are literals copied from the approved proposal's wording,
// not derived from the templates.
const closeArchiveRow = "A PR archives its completed OpenSpec change in a document-only commit after its approving review record and before auto-merge is armed (on Gitea, before it is marked ready);"

var adopterWording = map[string][]string{
	"AGENTS.md": {
		"Name the caller or spec scenario that needs it today; if there is none, do not build it.",
		"Defensive code names the concrete failure it prevents and how that failure occurs.",
		closeArchiveRow,
	},
	".agents/rules-index.md": {
		closeArchiveRow,
	},
	".agents/skills/ponytail/SKILL.md": {
		"Name the caller or spec scenario that needs it today; if there is none, do not build it.",
		"Defensive code names the concrete failure it prevents and how that failure occurs.",
		"A defence that turns a transient fault into a safety action is itself a hazard and needs the same justification as a feature.",
	},
	".agents/protocol.md": {
		"When an epic or milestone closes, a whole-repository review is due",
		"section whose bullets say in plain words what each decision triggers and changes for the user",
		"expected values are literals, a hand derivation shown in the test, or data from a named external source",
		"A helper that mirrors the control flow of the code under test is not an oracle",
		"Once the latest review record approves, move the change to `openspec/changes/archive/<date>-<id>/` in one commit touching only documents, which on GitHub needs no new record, and only then arm auto-merge.",
		"On Gitea, where every commit after the record needs a new one, make that move before the PR is marked ready.",
		"That commit ticks every task the change still lists, since `ateam state spec-check` fails an open task in a change archived since the base.",
	},
	".agents/contracts/architect.md": {
		"Keep the repository read-only except the change's `design.md`, the premises in its `tasks.md` and the bullets under `## Decisions you are making by approving` in its `proposal.md`;",
		"List each decision the design asks the owner to make in `proposal.md` under `## Decisions you are making by approving`",
	},
	// #781 review round 1: the MCP tool and the CLI stay under one preference,
	// neither a fallback for the other.
	".agents/skills/pickup/SKILL.md": {
		"Prefer calling the `ateam_state` MCP tool (`{\"action\": \"pickup\"}`) or running `ateam state pickup` in your checkout.",
	},
	".agents/skills/handoff/SKILL.md": {
		"Call the `ateam_state` MCP tool (`{\"action\": \"handoff\", ...}`) or run `ateam state handoff` in your checkout.",
	},
	".agents/skills/design/SKILL.md": {
		"`ateam state spec-check` fails a change with a `design.md` and no such bullet.",
	},
	"openspec/config.yaml": {
		"Open with a '## Decisions you are making by approving' section",
	},
	".agents/contracts/reviewer.md": {
		"For each test oracle, ask where its expected values came from",
		"A claim in a title, spec, comment or record cites its artifact",
		"reject `verified` or `proves` without an artifact.",
	},
}

// spec: openspec/specs/harness/spec.md#Requirement: Agent initialization and configuration parity
func TestAdopterWordingInGeneratedAndRepoFiles(t *testing.T) {
	generated := t.TempDir()
	if _, err := InitRepo(context.Background(), generated, Options{}); err != nil {
		t.Fatalf("InitRepo: %v", err)
	}
	for root, label := range map[string]string{generated: "generated", filepath.Join("..", ".."): "repository"} {
		for rel, sentences := range adopterWording {
			body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				t.Fatalf("%s %s: %v", label, rel, err)
			}
			for _, s := range sentences {
				if !strings.Contains(string(body), s) {
					t.Errorf("%s %s lacks %q", label, rel, s)
				}
			}
		}
	}
	// #478: unquoted, Markdown renders __pycache__ as bold "pycache". The
	// sentence is in the protocol init writes and, in this repository, in the
	// adoption guide's language boundaries (#619 option 3).
	const pycache = "target, .venv, and `__pycache__` directories"
	for _, f := range []struct{ label, path string }{
		{"generated .agents/protocol.md", filepath.Join(generated, ".agents", "protocol.md")},
		{"repository docs/adoption.md", filepath.Join("..", "..", "docs", "adoption.md")},
	} {
		body, err := os.ReadFile(f.path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), pycache) {
			t.Errorf("%s lacks %q", f.label, pycache)
		}
	}
}

// TestAgentsReadmeNamesEveryContract checks that both .agents/README.md copies name each contract
// ateam init writes, so no role is reachable only through a skill (#478). The oracle is the set of
// files the generated tree holds under .agents/contracts/, not the template text.
// spec: openspec/specs/harness/spec.md#Requirement: Agent initialization and configuration parity
func TestAgentsReadmeNamesEveryContract(t *testing.T) {
	generated := t.TempDir()
	if _, err := InitRepo(context.Background(), generated, Options{}); err != nil {
		t.Fatalf("InitRepo: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(generated, ".agents", "contracts"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("generated contracts: %v (%d files)", err, len(entries))
	}
	shipped, err := os.ReadFile(filepath.Join(generated, ".agents", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	repo, err := os.ReadFile(filepath.Join("..", "..", ".agents", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	brace := regexp.MustCompile(`\.agents/contracts/\{([a-z,]+)\}\.md`).FindStringSubmatch(string(shipped))
	if brace == nil {
		t.Fatal("generated .agents/README.md lacks the .agents/contracts/{...}.md list")
	}
	listed := map[string]bool{}
	for _, name := range strings.Split(brace[1], ",") {
		listed[name+".md"] = true
	}
	for _, e := range entries {
		if !listed[e.Name()] {
			t.Errorf("generated .agents/README.md does not list %s", e.Name())
		}
		if link := "(contracts/" + e.Name() + ")"; !strings.Contains(string(repo), link) {
			t.Errorf("repository .agents/README.md lacks the link %s", link)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Whole-repository review marker
func TestWholeReviewAdviceUnderAIP(t *testing.T) {
	// The AIP Close step replaces the default one, so it must carry the #399 advice on its own.
	_, aip := initWithPolicy(t, `{"version":1,"review_record":"aip",`+recordTiers+`}`)
	if want := "When an epic or milestone closes, a whole-repository review is due"; !strings.Contains(aip[".agents/protocol.md"], want) {
		t.Fatalf("AIP protocol lacks %q", want)
	}
}
