package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// captureBoth runs run with stdout and stderr redirected and returns its exit code and both outputs.
func captureBoth(t *testing.T, run func() int) (code int, stdout, stderr string) {
	t.Helper()
	code, stdout = captureStdout(t, func() int {
		c, e := captureStderr(t, run)
		stderr = e
		return c
	})
	return code, stdout, stderr
}

// Help on any command prints usage and exits 0 with no other effect. In an
// empty directory, running the command instead would fail (task, doctor,
// review gate, the state readers) or write files (init, handoff, sync), so a
// 0 exit with usage and an untouched directory shows that help ran alone.
//
// spec: harness / Command-line help and doctor exit status
func TestHelpExitsZeroWithNoEffect(t *testing.T) {
	commands := [][]string{
		{"hook"}, {"mcp"}, {"task"}, {"init"}, {"doctor"}, {"test-spec"}, {"mutate"}, {"serve"}, {"version"},
		{"review"}, {"review", "gate"}, {"review", "setup"}, {"review", "route"}, {"review", "check"},
		{"review", "compare"}, {"review", "request"}, {"review", "notify"}, {"review", "whole"},
		{"state"}, {"state", "status"}, {"state", "board"}, {"state", "pickup"}, {"state", "next"},
		{"state", "queue-check"}, {"state", "handoff"}, {"state", "read-handoff"}, {"state", "prune"},
		{"state", "holds"}, {"state", "debt"}, {"state", "spec-queue"}, {"state", "spec-check"},
		{"state", "sync"}, {"state", "mode"}, {"state", "writer"},
	}
	for _, cmd := range commands {
		for _, h := range []string{"-h", "--help", "help"} {
			args := append(append([]string{}, cmd...), h)
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				dir := t.TempDir()
				t.Chdir(dir)
				code, stdout, stderr := captureBoth(t, func() int { return run(args) })
				if code != 0 {
					t.Fatalf("run(%q) = %d, want 0\nstdout: %s\nstderr: %s", args, code, stdout, stderr)
				}
				out := stdout + stderr
				if !strings.Contains(strings.ToLower(out), "usage") {
					t.Fatalf("run(%q) printed no usage:\n%s", args, out)
				}
				if strings.Contains(out, "merge-check:") {
					t.Fatalf("run(%q) reached the forge lookup:\n%s", args, out)
				}
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatal(err)
				}
				if len(entries) != 0 {
					t.Fatalf("run(%q) wrote %s into the directory, want nothing", args, entries[0].Name())
				}
			})
		}
	}
}

// Help that names the command's own flags or targets, not only a usage word.
//
// spec: harness / Command-line help and doctor exit status
func TestHelpNamesFlags(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"mutate", "--help"}, []string{"-pkg", "-mutant", "-expect-text"}},
		{[]string{"task", "--help"}, []string{"list", "run"}},
		{[]string{"mcp", "--help"}, []string{"ateam mcp"}},
		{[]string{"version", "--help"}, []string{"--json"}},
		{[]string{"doctor", "--help"}, []string{"-check", "-models"}},
		{[]string{"review", "--help"}, []string{"setup", "route", "check", "compare", "gate", "request", "notify", "whole"}},
		{[]string{"review", "gate", "--help"}, []string{"--awaiting"}},
		{[]string{"state", "sync", "--help"}, []string{"-forge"}},
		{[]string{"state", "handoff", "--help"}, []string{"-goal", "-done-when"}},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			t.Chdir(t.TempDir())
			_, stdout, stderr := captureBoth(t, func() int { return run(tc.args) })
			for _, w := range tc.want {
				if !strings.Contains(stdout+stderr, w) {
					t.Errorf("run(%q) help lacks %q:\n%s%s", tc.args, w, stdout, stderr)
				}
			}
		})
	}
}

// spec: harness / Command-line help and doctor exit status
func TestUsageNamesEveryCommand(t *testing.T) {
	_, top := captureStdout(t, func() int { printUsage(); return 0 })
	for _, cmd := range []string{"hook", "mcp", "state", "task", "init", "review", "doctor", "test-spec", "mutate", "serve", "version"} {
		if !strings.Contains(top, "\n  "+cmd+" ") {
			t.Errorf("top-level usage does not list %q:\n%s", cmd, top)
		}
	}
	for _, w := range []string{"--agent", "--json", "setup, route, check, compare, gate, request, notify, whole",
		"next", "queue-check", "read-handoff", "prune", "writer"} {
		if !strings.Contains(top, w) {
			t.Errorf("top-level usage lacks %q:\n%s", w, top)
		}
	}
	if !strings.Contains(stateUsage, "sync         Sync issues and PRs from the configured forges (--forge github|gitea)") {
		t.Errorf("state usage does not name sync --forge:\n%s", stateUsage)
	}
	for _, sub := range []string{"next", "queue-check", "prune", "writer"} {
		if !strings.Contains(stateUsage, "\n  "+sub+" ") {
			t.Errorf("state usage does not list %q", sub)
		}
	}
}

// spec: harness / Command-line help and doctor exit status
func TestDoctorExit(t *testing.T) {
	for _, tc := range []struct {
		passed, check bool
		want          int
	}{
		{passed: true, check: false, want: 0},
		{passed: true, check: true, want: 0},
		{passed: false, check: false, want: 0},
		{passed: false, check: true, want: 1},
	} {
		if got := doctorExit(tc.passed, tc.check); got != tc.want {
			t.Errorf("doctorExit(passed=%v, check=%v) = %d, want %d", tc.passed, tc.check, got, tc.want)
		}
	}

	// A directory with no Taskfile.yml fails the verify-target check, a violation.
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := captureStdout(t, func() int { return runDoctor(root, nil) })
	if code != 0 || !strings.Contains(out, `"passed": false`) {
		t.Fatalf("doctor = %d with passed false in report? %v; want 0 and a failing report", code, strings.Contains(out, `"passed": false`))
	}
	code, out = captureStdout(t, func() int { return runDoctor(root, []string{"--check"}) })
	if code != 1 || !strings.Contains(out, `"passed": false`) {
		t.Fatalf("doctor --check = %d; want 1 and a failing report", code)
	}
}
