package state

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const designPolicyFixture = `{"version":1,
"model_tiers":{"frontier":["claude:opus"]},
"effort_bands":{"claude":{"high":["high"]},"codex":{"high":["high"]},"gemini":{"high":["high"]}},
"cross_provider":false,
"design_paths":["src/arming.rs","src/actuator/**"]}`

// designRepo makes a repository whose main branch holds the policy and src/, then checks out a feature branch.
func designRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".agents/review-policy.json", designPolicyFixture)
	write("src/arming.rs", "fn arm() {}\n")
	write("src/actuator/out.rs", "fn out() {}\n")
	write("src/actuator.rs", "fn other() {}\n")
	write("docs/readme.md", "hi\n")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"}, {"config", "user.email", "t@example.com"}, {"config", "user.name", "t"},
		{"add", "."}, {"commit", "-qm", "base"}, {"checkout", "-qb", "feature"},
	} {
		designGit(t, root, args...)
	}
	return root
}

func designGit(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func designWrite(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Design-track trigger paths
func TestCheckDesignPaths(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		edit    func(t *testing.T, root string)
		failing []string // changed paths the check must name, in order
	}{
		{"exact glob without design", func(t *testing.T, root string) {
			designWrite(t, root, "src/arming.rs", "fn arm() { disarm() }\n")
		}, []string{"src/arming.rs"}},
		{"subtree glob, committed and untracked", func(t *testing.T, root string) {
			designWrite(t, root, "src/actuator/out.rs", "fn out() { 1 }\n")
			designGit(t, root, "commit", "-qam", "edit")
			designWrite(t, root, "src/actuator/new/deep.rs", "fn deep() {}\n")
		}, []string{"src/actuator/new/deep.rs", "src/actuator/out.rs"}},
		{"deleted trigger file", func(t *testing.T, root string) {
			designGit(t, root, "rm", "-q", "src/arming.rs")
		}, []string{"src/arming.rs"}},
		{"rename out of a trigger path", func(t *testing.T, root string) {
			designGit(t, root, "mv", "src/arming.rs", "src/safe.rs")
			designGit(t, root, "commit", "-qm", "rename")
		}, []string{"src/arming.rs"}},
		{"rename elsewhere does not hide a trigger edit", func(t *testing.T, root string) {
			designGit(t, root, "mv", "docs/readme.md", "docs/guide.md")
			designWrite(t, root, "src/arming.rs", "fn arm() { 6 }\n")
			designGit(t, root, "commit", "-qam", "rename and edit")
		}, []string{"src/arming.rs"}},
		{"in-flight design satisfies", func(t *testing.T, root string) {
			designWrite(t, root, "src/arming.rs", "fn arm() { disarm() }\n")
			designWrite(t, root, "openspec/changes/arm-1/design.md", "# Design\n")
		}, nil},
		{"archived design satisfies", func(t *testing.T, root string) {
			designWrite(t, root, "src/actuator/out.rs", "fn out() { 2 }\n")
			designWrite(t, root, "openspec/changes/archive/2026-11-24-arm-1/design.md", "# Design\n")
			designGit(t, root, "add", ".")
			designGit(t, root, "commit", "-qm", "with design")
		}, nil},
		{"sibling of a subtree glob and other paths pass", func(t *testing.T, root string) {
			designWrite(t, root, "src/actuator.rs", "fn other() { 3 }\n")
			designWrite(t, root, "docs/readme.md", "changed\n")
		}, nil},
		{"proposal alone is not a design", func(t *testing.T, root string) {
			designWrite(t, root, "src/arming.rs", "fn arm() { 4 }\n")
			designWrite(t, root, "openspec/changes/arm-1/proposal.md", "# P\n")
		}, []string{"src/arming.rs"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := designRepo(t)
			tc.edit(t, root)
			report, failures, err := CheckDesignPaths(ctx, root, "main")
			if err != nil {
				t.Fatalf("CheckDesignPaths: %v", err)
			}
			if len(failures) != len(tc.failing) {
				t.Fatalf("failures = %q, want one each for %q", failures, tc.failing)
			}
			for i, p := range tc.failing {
				if !strings.HasPrefix(failures[i], "design paths: "+p+" matches design_paths ") || !strings.Contains(failures[i], "design.md") {
					t.Errorf("failure %d = %q, want it to name %s, its glob and design.md", i, failures[i], p)
				}
			}
			if tc.failing == nil && !strings.HasPrefix(report, "design paths: ok") {
				t.Errorf("report = %q, want an ok line", report)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Design-track trigger paths
func TestCheckDesignPathsBase(t *testing.T) {
	ctx := context.Background()
	root := designRepo(t)
	designWrite(t, root, "src/arming.rs", "fn arm() { 5 }\n")

	report, failures, err := CheckDesignPaths(ctx, root, "")
	if err != nil || failures != nil || !strings.HasPrefix(report, "design paths: not checked") {
		t.Fatalf("no origin: report=%q failures=%q err=%v, want a visible not-checked line and no failure", report, failures, err)
	}
	if _, _, err := CheckDesignPaths(ctx, root, "origin/nope"); err == nil {
		t.Fatal("an explicit base that does not resolve must fail, not skip")
	}
	designGit(t, root, "update-ref", "refs/remotes/origin/main", "main")
	if _, failures, err := CheckDesignPaths(ctx, root, ""); err != nil || len(failures) != 1 {
		t.Fatalf("origin/main present: failures=%q err=%v, want the default base found and one failure", failures, err)
	}
	if err := os.WriteFile(filepath.Join(root, ".agents", "review-policy.json"), []byte(strings.Replace(designPolicyFixture, `,
"design_paths":["src/arming.rs","src/actuator/**"]`, "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if report, failures, err := CheckDesignPaths(ctx, root, "main"); report != "" || failures != nil || err != nil {
		t.Fatalf("no design_paths: report=%q failures=%q err=%v, want nothing", report, failures, err)
	}
}

const archivedTasksFixture = "# Tasks\n\n## 1. Work\n\n- [x] 1.1 Done.\n- [ ] 1.2 Left open.\n  - [ ] nested step\n- [~] 1.3 Skipped.\n"

// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestCheckArchivedTasks(t *testing.T) {
	ctx := context.Background()
	const arch = "openspec/changes/archive/2026-12-02-x-1/tasks.md"
	openAt := func(lines ...int) []string {
		var want []string
		for _, n := range lines {
			want = append(want, fmt.Sprintf("%s:%d: open task in a change archived since main", arch, n))
		}
		return want
	}
	for _, tc := range []struct {
		name string
		edit func(t *testing.T, root string)
		want []string
	}{
		{"git mv without the tick, committed", func(t *testing.T, root string) {
			designWrite(t, root, "openspec/changes/x-1/tasks.md", archivedTasksFixture)
			designGit(t, root, "add", ".")
			designGit(t, root, "commit", "-qm", "change")
			if err := os.MkdirAll(filepath.Join(root, "openspec", "changes", "archive"), 0o755); err != nil {
				t.Fatal(err)
			}
			designGit(t, root, "mv", "openspec/changes/x-1", "openspec/changes/archive/2026-12-02-x-1")
			designGit(t, root, "commit", "-qm", "archive")
		}, openAt(6, 7)},
		{"untracked archive", func(t *testing.T, root string) {
			designWrite(t, root, arch, archivedTasksFixture)
		}, openAt(6, 7)},
		{"every task ticked or skipped", func(t *testing.T, root string) {
			designWrite(t, root, arch, "## 1. Work\n\n- [x] 1.1 Done.\n- [X] 1.2 Done.\n- [~] 1.3 Skipped.\n")
		}, nil},
		{"in-flight change keeps its open tasks", func(t *testing.T, root string) {
			designWrite(t, root, "openspec/changes/x-1/tasks.md", archivedTasksFixture)
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := designRepo(t)
			tc.edit(t, root)
			report, failures, err := CheckArchivedTasks(ctx, root, "main")
			if err != nil {
				t.Fatalf("CheckArchivedTasks: %v", err)
			}
			if strings.Join(failures, "\n") != strings.Join(tc.want, "\n") {
				t.Fatalf("failures = %q, want %q", failures, tc.want)
			}
			if tc.want == nil && !strings.HasPrefix(report, "archived tasks: ok") {
				t.Errorf("report = %q, want an ok line", report)
			}
		})
	}

	t.Run("archive already on the base is not re-checked", func(t *testing.T) {
		const gone = "openspec/changes/archive/2026-11-01-old-3/tasks.md"
		root := designRepo(t)
		designGit(t, root, "checkout", "-q", "main")
		designWrite(t, root, arch, archivedTasksFixture)
		designWrite(t, root, gone, archivedTasksFixture)
		designGit(t, root, "add", ".")
		designGit(t, root, "commit", "-qm", "old archives")
		designGit(t, root, "checkout", "-q", "feature")
		designGit(t, root, "merge", "-q", "main")
		designWrite(t, root, arch, archivedTasksFixture+"- [ ] 1.4 Added later.\n")
		designGit(t, root, "commit", "-qam", "edit old archive")
		designWrite(t, root, "openspec/changes/archive/2026-12-02-y-2/tasks.md", "- [x] 1.1 Done.\n")
		designGit(t, root, "add", ".")
		designGit(t, root, "commit", "-qm", "new archive")
		if report, failures, err := CheckArchivedTasks(ctx, root, "main"); err != nil || failures != nil || report != "archived tasks: ok (1 tasks.md archived since main)\n" {
			t.Fatalf("modified old archive: report=%q failures=%q err=%v, want only the new archive checked", report, failures, err)
		}
		designGit(t, root, "rm", "-q", gone)
		if report, failures, err := CheckArchivedTasks(ctx, root, "main"); err != nil || failures != nil || report != "archived tasks: ok (1 tasks.md archived since main)\n" {
			t.Fatalf("deleted old archive: report=%q failures=%q err=%v, want only the new archive checked", report, failures, err)
		}
	})

	t.Run("base", func(t *testing.T) {
		root := designRepo(t)
		designWrite(t, root, arch, archivedTasksFixture)
		report, failures, err := CheckArchivedTasks(ctx, root, "")
		if err != nil || failures != nil || !strings.HasPrefix(report, "archived tasks: not checked (") {
			t.Fatalf("no origin: report=%q failures=%q err=%v, want a visible not-checked line and no failure", report, failures, err)
		}
		if _, _, err := CheckArchivedTasks(ctx, root, "origin/nope"); err == nil {
			t.Fatal("an explicit base that does not resolve must fail, not skip")
		}
		designGit(t, root, "update-ref", "refs/remotes/origin/main", "main")
		if _, failures, err := CheckArchivedTasks(ctx, root, ""); err != nil || len(failures) != 2 || !strings.HasSuffix(failures[0], "since origin/main") {
			t.Fatalf("origin/main present: failures=%q err=%v, want the default base found and two failures", failures, err)
		}
	})

	t.Run("spec-check exits 1 without design_paths", func(t *testing.T) {
		t.Setenv("PATH", gitOnlyPath(t)) // git, but no host openspec validating this fixture
		root := designRepo(t)
		designWrite(t, root, "openspec/config.yaml", "schema: spec-driven\n")
		if err := os.Remove(filepath.Join(root, ".agents", "review-policy.json")); err != nil {
			t.Fatal(err)
		}
		designWrite(t, root, arch, archivedTasksFixture)
		out, code, err := RunSpecCheck(ctx, root, "main")
		if code != 1 || err == nil || !strings.Contains(out, arch+":6: open task in a change archived since main\n") {
			t.Fatalf("RunSpecCheck: code=%d err=%v out=%q, want exit 1 naming %s:6", code, err, out, arch)
		}
	})
}

// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestRunSpecCheckUnreadableArchivedTasks(t *testing.T) {
	ctx := context.Background()
	const arch = "openspec/changes/archive/2026-12-02-x-1/tasks.md"
	// UTF-16LE with a byte-order mark, as Python's str.encode("utf-16") writes "## Tasks\n\n- [ ] Still open\n".
	utf16 := []byte{0xff, 0xfe}
	for _, r := range "## Tasks\n\n- [ ] Still open\n" {
		utf16 = append(utf16, byte(r), 0)
	}
	for _, tc := range []struct {
		name string
		body []byte
		code int
		want string // a substring of the error (exit 2) or of the output (exit 1)
	}{
		{"UTF-16 with an open task", utf16, 2, "archived tasks: queue unavailable: cannot read " + arch + ": not valid UTF-8"},
		{"UTF-8 with trailing invalid bytes", []byte("## Tasks\n\n- [ ] Still open\n\xff\xfe"), 2, "cannot read " + arch + ": not valid UTF-8"},
		{"valid UTF-8 open task (control)", []byte("## Tasks\n\n- [ ] Still open\n"), 1, arch + ":3: open task in a change archived since main\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PATH", gitOnlyPath(t)) // git, but no host openspec validating this fixture
			root := designRepo(t)
			designWrite(t, root, "openspec/config.yaml", "schema: spec-driven\n")
			designWrite(t, root, arch, string(tc.body))
			designGit(t, root, "add", ".")
			designGit(t, root, "commit", "-qm", "archive")
			out, code, err := RunSpecCheck(ctx, root, "main")
			if code != tc.code || err == nil {
				t.Fatalf("RunSpecCheck: code=%d err=%v out=%q, want exit %d", code, err, out, tc.code)
			}
			if got := err.Error(); tc.code == 2 && !strings.Contains(got, tc.want) {
				t.Errorf("err = %q, want it to contain %q", got, tc.want)
			}
			if tc.code == 1 && !strings.Contains(out, tc.want) {
				t.Errorf("out = %q, want it to contain %q", out, tc.want)
			}
		})
	}

	t.Run("unreadable file", func(t *testing.T) {
		t.Setenv("PATH", gitOnlyPath(t))
		root := designRepo(t)
		designWrite(t, root, "openspec/config.yaml", "schema: spec-driven\n")
		designWrite(t, root, arch, "- [ ] Still open\n")
		p := filepath.Join(root, filepath.FromSlash(arch))
		if err := os.Chmod(p, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
		if _, err := os.ReadFile(p); err == nil {
			t.Skip("running with permission to read a mode-0 file (root?)")
		}
		_, code, err := RunSpecCheck(ctx, root, "main")
		if code != 2 || err == nil || !strings.Contains(err.Error(), "cannot read "+arch) {
			t.Fatalf("RunSpecCheck: code=%d err=%v, want exit 2 naming %s", code, err, arch)
		}
	})
}
