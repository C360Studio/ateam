//go:build unix

package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spec: openspec/specs/harness/spec.md#Requirement: Task target discovery and validation
func TestMCPTaskToolReturnsOutputAndErrorOnce(t *testing.T) {
	// Correct: a task that exits non-zero returns its output and then the error, each once. Wrong: only the error,
	// which since #469 no longer carries the output, so the agent cannot see why the task stopped.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Taskfile.yml"), []byte("version: '3'\ntasks:\n  fmt:\n    desc: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	fake := `#!/bin/sh
if [ "$3" = "--list-all" ]; then
  echo '{"tasks":[{"name":"fmt","task":"fmt","desc":"x"}]}'
  exit 0
fi
printf boom-output
exit 1
`
	if err := os.WriteFile(filepath.Join(bin, "task"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	text, isErr := execTaskTool(context.Background(), dir, json.RawMessage(`{"target":"fmt"}`))
	want := "boom-output\ntask fmt failed: exit status 1"
	if !isErr || text != want {
		t.Fatalf("ateam_task on a task exiting 1: isErr=%v, text %q, want %q", isErr, text, want)
	}
	if strings.Count(text, "boom-output") != 1 {
		t.Fatalf("output repeated in %q", text)
	}
}
