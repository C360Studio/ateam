package bootstrap

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// shippedTaskTarget matches a Task target the generated text tells an agent to run: a backticked `task <name>`, or a
// namespaced `task a:b` anywhere (an unquoted YAML rule). Prose such as "every task the change lists" matches neither.
var shippedTaskTarget = regexp.MustCompile("`task ([a-z][a-z:-]*)|\\btask ([a-z]+:[a-z:-]+)")

// The Quick start Taskfile defines only verify, and doctor checks only verify (#618): every other target the
// generated text names fails in an adopting repository with `unknown task target`.
//
// spec: harness / Doctor checks the verify target
func TestInitNamesNoTaskTargetButVerify(t *testing.T) {
	dir := t.TempDir()
	result, err := InitRepo(context.Background(), dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Written) < 10 {
		t.Fatalf("InitRepo wrote %d files, want the full instruction set: the scan below would prove nothing", len(result.Written))
	}
	verifySeen := 0
	for _, rel := range result.Written {
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range shippedTaskTarget.FindAllStringSubmatch(string(data), -1) {
			name := m[1] + m[2]
			if name == "verify" {
				verifySeen++
				continue
			}
			t.Errorf("generated %s names `task %s`; the Quick start Taskfile defines only verify", rel, name)
		}
	}
	// Assertion activation: the generated text names task verify, so a scan that matched nothing would show here.
	if verifySeen == 0 {
		t.Fatal("no generated file names `task verify`: the pattern no longer matches the shipped text")
	}
}

// spec: harness / Doctor checks the verify target
func TestQuickStartVerifyRunsAteamChecks(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readme := string(data)
	start := strings.Index(readme, "## Quick start")
	if start < 0 {
		t.Fatal("README.md has no ## Quick start section")
	}
	quick := readme[start:]
	if end := strings.Index(quick[len("## Quick start"):], "\n## "); end >= 0 {
		quick = quick[:len("## Quick start")+end]
	}
	sample := regexp.MustCompile("(?s)```yaml\n(.*?)```").FindStringSubmatch(quick)
	if sample == nil {
		t.Fatal("README.md Quick start has no yaml Taskfile sample")
	}
	for _, line := range []string{"- ateam state spec-check\n", "- ateam test-spec\n", "- ateam doctor --check\n"} {
		if !strings.Contains(sample[1], line) {
			t.Errorf("README.md Quick start verify sample lacks %q", strings.TrimSpace(line))
		}
	}
}
