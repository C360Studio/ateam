package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c360studio/ateam/internal/bootstrap"
)

func mkdirFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestFindRepoRootPrefersGit(t *testing.T) {
	// The #621 shape: services/api has its own AGENTS.md under a git repository.
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	api := filepath.Join(root, "services", "api")
	mkdirFile(t, filepath.Join(api, "AGENTS.md"), "# api\n")
	mkdirFile(t, filepath.Join(root, "AGENTS.md"), "# root\n")
	if got := findRepoRoot(api); got != root {
		t.Fatalf("findRepoRoot(services/api) = %q, want the git root %q", got, root)
	}

	// A linked worktree's .git is a file.
	wt := t.TempDir()
	mkdirFile(t, filepath.Join(wt, ".git"), "gitdir: /elsewhere\n")
	mkdirFile(t, filepath.Join(wt, "pkg", "AGENTS.md"), "# pkg\n")
	if got := findRepoRoot(filepath.Join(wt, "pkg")); got != wt {
		t.Fatalf("findRepoRoot(worktree/pkg) = %q, want %q", got, wt)
	}

	// With no .git above, the nearest AGENTS.md directory is the root, else the start directory.
	plain := t.TempDir()
	mkdirFile(t, filepath.Join(plain, "AGENTS.md"), "# plain\n")
	deep := filepath.Join(plain, "a", "b")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findRepoRoot(deep); got != plain {
		t.Fatalf("findRepoRoot without git = %q, want %q", got, plain)
	}
	bare := t.TempDir()
	if got := findRepoRoot(bare); got != bare {
		t.Fatalf("findRepoRoot with no marker = %q, want the start %q", got, bare)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestStateSyncRejectsUnknownForge(t *testing.T) {
	for _, name := range []string{"typo", "local", " LOCAL "} {
		dir := t.TempDir()
		gitRun(t, dir, "init", "-q", "-b", "main")
		code, errOut := captureStderr(t, func() int { return runStateSync(dir, []string{"--forge", name}) })
		if code != 2 || !strings.Contains(errOut, "want github or gitea") {
			t.Fatalf("sync --forge %q = %d, %q; want exit 2 naming github and gitea", name, code, errOut)
		}
		if _, err := os.Stat(filepath.Join(dir, ".ateam", "state.json")); !os.IsNotExist(err) {
			t.Fatalf("sync --forge %q wrote state (stat err %v); want nothing written", name, err)
		}
	}
	// Case and spaces are normalized: a known name passes validation and fails later, if at all, not with exit 2.
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	t.Setenv("PATH", t.TempDir())
	if code, errOut := captureStderr(t, func() int { return runStateSync(dir, []string{"--forge", " GitHub "}) }); code == 2 {
		t.Fatalf("sync --forge GitHub = 2, %q; want it past validation", errOut)
	}
}

// spec: harness / Doctor checks the verify target
func TestDoctorPrintsEmptyViolations(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	t.Setenv("HOME", t.TempDir())
	if _, err := bootstrap.InitRepo(context.Background(), dir, bootstrap.Options{}); err != nil {
		t.Fatal(err)
	}
	mkdirFile(t, filepath.Join(dir, "Taskfile.yml"), "version: '3'\ntasks:\n  verify:\n    cmds:\n      - echo ok\n")
	code, out := captureStdout(t, func() int { return runDoctor(dir, nil) })
	if code != 0 || !strings.Contains(out, `"violations": []`) {
		t.Fatalf("doctor = %d; want exit 0 and \"violations\": []\n%s", code, out)
	}
}

// spec: harness / Durable shared state and five-field handoff
func TestPickupShowsNestedStateFromSubdirectory(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-q", "-b", "main")
	api := filepath.Join(root, "services", "api")
	mkdirFile(t, filepath.Join(api, "AGENTS.md"), "# api\n")
	mkdirFile(t, filepath.Join(api, ".ateam", "state.json"), `{"handoffs":{"claude@feat":{"goal":"nested goal","agent":"claude","branch":"feat"}}}`)

	t.Chdir(api)
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repoRoot := findRepoRoot(cwd)
	if _, err := os.Stat(filepath.Join(repoRoot, ".git")); err != nil {
		t.Fatalf("root %q is not the git root", repoRoot)
	}
	_, out := captureStdout(t, func() int { return runStatePickup(repoRoot, nil) })
	if !strings.Contains(out, "Nested state (no longer read since #621): ") || !strings.Contains(out, "    handoff: nested goal (claude@feat, ") {
		t.Fatalf("pickup from services/api lacks the nested-state notice:\n%s", out)
	}

	t.Chdir(root)
	_, out = captureStdout(t, func() int { return runStatePickup(repoRoot, nil) })
	if strings.Contains(out, "Nested state") {
		t.Fatalf("pickup from the root shows a nested-state notice:\n%s", out)
	}
}
