package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// rulesIndexTestFile matches a backticked test file path: a Go test file, or a
// Vitest file ending in .test or .spec plus a JavaScript or TypeScript extension.
var rulesIndexTestFile = regexp.MustCompile("`([A-Za-z0-9_./-]+(?:_test\\.go|\\.(?:test|spec)\\.(?:ts|tsx|js|jsx)))`")

// rulesIndexMissingTestFiles reads the enforcement column (the last cell of
// each table row) of a rules index and returns how many test file paths it
// names and, for each that does not exist under root, "line N: path".
func rulesIndexMissingTestFiles(root, index string) (named int, missing []string) {
	for i, line := range strings.Split(index, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
			continue
		}
		cells := strings.Split(strings.TrimSuffix(line, "|"), "|")
		last := cells[len(cells)-1]
		for _, m := range rulesIndexTestFile.FindAllStringSubmatch(last, -1) {
			named++
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(m[1]))); err != nil {
				missing = append(missing, fmt.Sprintf("line %d: %s", i+1, m[1]))
			}
		}
	}
	return named, missing
}

// spec: harness / Agent initialization and configuration parity
func TestRulesIndexNamesExistingTestFiles(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, ".agents", "rules-index.md"))
	if err != nil {
		t.Fatal(err)
	}
	named, missing := rulesIndexMissingTestFiles(root, string(data))
	if named == 0 {
		t.Fatal(".agents/rules-index.md names no test file in its enforcement column: the check would prove nothing")
	}
	for _, m := range missing {
		t.Errorf(".agents/rules-index.md %s does not exist", m)
	}
}

// spec: harness / Agent initialization and configuration parity
func TestRulesIndexMissingTestFilesSensitivity(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{"internal/state/state_test.go", "ui/src/board.test.ts"} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	index := strings.Join([]string{
		"| Gate | Rule | Enforcement & Test |",
		"| --- | --- | --- |",
		"| `verify` | Rule naming `internal/rule/ignored_test.go` in its rule cell | `internal/state/state_test.go` (`TestScanShortcuts`) |",
		"| `verify` | Another rule | `internal/state/missing_test.go`; `ui/src/board.test.ts`; `ui/src/gone.spec.tsx` |",
		"Prose naming `internal/prose/missing_test.go` outside a table.",
	}, "\n")

	named, missing := rulesIndexMissingTestFiles(root, index)
	if named != 4 {
		t.Errorf("named = %d, want 4 (enforcement cells only)", named)
	}
	want := []string{"line 4: internal/state/missing_test.go", "line 4: ui/src/gone.spec.tsx"}
	if strings.Join(missing, "\n") != strings.Join(want, "\n") {
		t.Errorf("missing = %q, want %q", missing, want)
	}

	if named, missing := rulesIndexMissingTestFiles(root, "| Gate | Rule | Enforcement & Test |\n| `review` | A rule | code review |\n"); named != 0 || len(missing) != 0 {
		t.Errorf("index with no test file: named = %d, missing = %q, want 0 and none", named, missing)
	}
}
