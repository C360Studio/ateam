package bootstrap

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// rulesIndexTestFile matches a backticked test file path: a Go test file, or a
// Vitest file ending in .test or .spec plus a JavaScript or TypeScript extension.
var rulesIndexTestFile = regexp.MustCompile("`([A-Za-z0-9_./-]+(?:_test\\.go|\\.(?:test|spec)\\.(?:ts|tsx|js|jsx)))`")

// rulesIndexBacktick matches one backticked span.
var rulesIndexBacktick = regexp.MustCompile("`([^`]+)`")

// rulesIndexTestFunc matches a Go test, fuzz or example function name.
var rulesIndexTestFunc = regexp.MustCompile(`^(?:Test|Fuzz|Example)[A-Za-z0-9_]*$`)

// rulesIndexMissing reads the enforcement column (the last cell of each table
// row) of a rules index. It returns how many test file paths it names and, as
// "line N: ...", each test file that does not exist under root and each
// backticked Test, Fuzz or Example name that no _test.go file declares in the
// directory of the path named before it in the same cell.
func rulesIndexMissing(root, index string) (named int, missing []string) {
	decls := map[string]string{} // directory -> concatenated _test.go sources
	declared := func(dir, name string) bool {
		src, ok := decls[dir]
		if !ok {
			files, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*_test.go"))
			var b strings.Builder
			for _, f := range files {
				data, err := os.ReadFile(f)
				if err == nil {
					b.Write(data)
					b.WriteByte('\n')
				}
			}
			src = b.String()
			decls[dir] = src
		}
		return regexp.MustCompile(`(?m)^func ` + regexp.QuoteMeta(name) + `\(`).MatchString(src)
	}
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
				missing = append(missing, fmt.Sprintf("line %d: %s does not exist", i+1, m[1]))
			}
		}
		cited := "" // the nearest backticked path before a name in this cell
		for _, m := range rulesIndexBacktick.FindAllStringSubmatch(last, -1) {
			span := m[1]
			switch {
			case strings.Contains(span, "/") && !strings.Contains(span, " "):
				cited = span
			case !rulesIndexTestFunc.MatchString(span):
			case cited == "":
				missing = append(missing, fmt.Sprintf("line %d: %s has no path before it in its cell", i+1, span))
			case !declared(path.Dir(cited), span):
				missing = append(missing, fmt.Sprintf("line %d: %s is not declared in a _test.go file in %s", i+1, span, path.Dir(cited)))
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
	named, missing := rulesIndexMissing(root, string(data))
	if named == 0 {
		t.Fatal(".agents/rules-index.md names no test file in its enforcement column: the check would prove nothing")
	}
	for _, m := range missing {
		t.Errorf(".agents/rules-index.md %s", m)
	}
}

// spec: harness / Agent initialization and configuration parity
func TestRulesIndexMissingTestFilesSensitivity(t *testing.T) {
	root := t.TempDir()
	for rel, body := range map[string]string{
		"internal/state/state_test.go": "package state\n\nfunc TestScanShortcuts(t *testing.T) {}\n",
		"internal/other/other_test.go": "package other\n\nfunc TestElsewhere(t *testing.T) {}\n",
		"internal/review/gate_test.go": "package review\n\nfunc TestGateGitea(t *testing.T) {}\n",
		"app/src/list.test.ts":         "",
	} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	index := strings.Join([]string{
		"| Gate | Rule | Enforcement & Test |",
		"| --- | --- | --- |",
		"| `verify` | Rule naming `internal/rule/ignored_test.go` and `TestInRuleCell` in its rule cell | `internal/state/state_test.go` (`TestScanShortcuts`) |",
		"| `verify` | Another rule | `internal/state/missing_test.go`; `app/src/list.test.ts`; `app/src/gone.spec.tsx` |",
		"| `verify` | Renamed | `internal/state/state_test.go` (`TestScanShortcutsRenamed`, `TestScan`, `TestElsewhere`) |",
		"| `verify` | No path | `TestScanShortcuts` via `Taskfile.yml`; `internal/review/gate.go` (`ateam review gate`, `TestGateGitea`) |",
		"Prose naming `internal/prose/missing_test.go` and `TestInProse` outside a table.",
	}, "\n")

	named, missing := rulesIndexMissing(root, index)
	if named != 5 {
		t.Errorf("named = %d, want 5 (enforcement cells only)", named)
	}
	want := []string{
		"line 4: internal/state/missing_test.go does not exist",
		"line 4: app/src/gone.spec.tsx does not exist",
		"line 5: TestScanShortcutsRenamed is not declared in a _test.go file in internal/state",
		"line 5: TestScan is not declared in a _test.go file in internal/state",
		"line 5: TestElsewhere is not declared in a _test.go file in internal/state",
		"line 6: TestScanShortcuts has no path before it in its cell",
	}
	if strings.Join(missing, "\n") != strings.Join(want, "\n") {
		t.Errorf("missing =\n%s\nwant\n%s", strings.Join(missing, "\n"), strings.Join(want, "\n"))
	}

	if named, missing := rulesIndexMissing(root, "| Gate | Rule | Enforcement & Test |\n| `review` | A rule | code review |\n"); named != 0 || len(missing) != 0 {
		t.Errorf("index with no test file: named = %d, missing = %q, want 0 and none", named, missing)
	}
}
