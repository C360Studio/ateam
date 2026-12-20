package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/state"
)

// newWorktreeRepo builds a main checkout on main with a linked worktree on claude/x at
// <main>/.worktrees/claude-x, a fake gh that logs every call and reports open PR #7 for claude/x only,
// and session sess-534 in the environment. The server under test is rooted at the main checkout (#534).
func newWorktreeRepo(t *testing.T) (mainDir, wtDir, ghLog string) {
	t.Helper()
	oldRead := state.HandoffCommentReadTimeout
	state.HandoffCommentReadTimeout = time.Minute
	t.Cleanup(func() { state.HandoffCommentReadTimeout = oldRead })
	mainDir = t.TempDir()
	wtDir = filepath.Join(mainDir, ".worktrees", "claude-x")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"remote", "add", "origin", "https://github.com/c360/ateam.git"},
		{"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "seed"},
		{"worktree", "add", "-q", "-b", "claude/x", wtDir},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = mainDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	binDir := t.TempDir()
	ghLog = filepath.Join(binDir, "gh.log")
	fake := "#!/bin/sh\necho \"$@\" >> '" + ghLog + "'\ncase \"$*\" in 'pr list --head claude/x '*) printf '[{\"number\":7}]';; 'pr list '*) printf '[]';; esac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(binDir, "gh"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	for k, v := range map[string]string{"ATEAM_AGENT": "claude", "ATEAM_SESSION_ID": "sess-534", "CLAUDE_CODE_SESSION_ID": "", "CLAUDE_SESSION_ID": "", "CODEX_SESSION_ID": "", "GEMINI_SESSION_ID": "", "ATEAM_FORGE": "", "GITEA_URL": "", "HC_TERMINAL_ID": ""} {
		t.Setenv(k, v)
	}
	for _, d := range []string{mainDir, wtDir} {
		if _, err := state.Update(d, func(cur *state.State) error {
			cur.Forge, cur.ForgesConfigured = state.ForgeConfig{Provider: state.ForgeGitHub, Owner: "c360", Repo: "ateam"}, true
			return nil
		}); err != nil {
			t.Fatalf("seed forge in %s: %v", d, err)
		}
	}
	return mainDir, wtDir, ghLog
}

func writeLease(t *testing.T, dir, session string) []byte {
	t.Helper()
	return writeLeaseSeen(t, dir, session, time.Now().UTC())
}

func writeLeaseSeen(t *testing.T, dir, session string, seen time.Time) []byte {
	t.Helper()
	lease := []byte(`{"agent":"claude","session_id":"` + session + `","pid":` + strconv.Itoa(os.Getpid()) + `,"last_seen":"` + seen.Format(time.RFC3339) + `"}`)
	if err := os.MkdirAll(filepath.Dir(state.WriterLeasePath(dir)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state.WriterLeasePath(dir), lease, 0o644); err != nil {
		t.Fatal(err)
	}
	return lease
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return b
}

func stateCall(root, raw string) (string, bool) {
	return execStateTool(context.Background(), root, json.RawMessage(raw), "", "test")
}

func dirArg(d string) string {
	b, _ := json.Marshal(d)
	return string(b)
}

// spec: harness / MCP state acts on the caller's checkout
func TestMCPStateDirActsOnLinkedWorktree(t *testing.T) {
	// Right: with dir naming the linked worktree, pickup reports claude/x and the handoff lands in
	// claude@claude/x and on PR #7. Wrong (the #534 bug): both act on main and the post is skipped.
	mainDir, wtDir, ghLog := newWorktreeRepo(t)

	text, isErr := stateCall(mainDir, `{"action":"pickup"}`)
	if isErr || !strings.Contains(text, "branch=main ") || strings.Contains(text, "WARNING: this session's writer lease") {
		t.Fatalf("pickup without dir and with no lease: isErr=%v\n%s", isErr, text)
	}
	for _, d := range []string{wtDir, filepath.Join(".worktrees", "claude-x")} {
		text, isErr = stateCall(mainDir, `{"action":"pickup","dir":`+dirArg(d)+`}`)
		if isErr || !strings.Contains(text, "branch=claude/x ") {
			t.Fatalf("pickup with dir %q: isErr=%v\n%s", d, isErr, text)
		}
	}

	text, isErr = stateCall(mainDir, `{"action":"handoff","agent":"claude","goal":"Worktree goal","dir":`+dirArg(wtDir)+`}`)
	if isErr || !strings.Contains(text, "PR comment: posted") {
		t.Fatalf("handoff with dir: isErr=%v\n%s", isErr, text)
	}
	wtState, err := state.Load(wtDir)
	if err != nil {
		t.Fatal(err)
	}
	if h := wtState.Handoffs["claude@claude/x"]; h == nil || h.Goal != "Worktree goal" {
		t.Fatalf("worktree slot claude@claude/x = %+v, want the handoff", h)
	}
	mainState, err := state.Load(mainDir)
	if err != nil {
		t.Fatal(err)
	}
	for key, h := range mainState.Handoffs {
		if h != nil && h.Goal == "Worktree goal" {
			t.Fatalf("handoff also landed in the main checkout's slot %s", key)
		}
	}
	if got := string(readFile(t, ghLog)); !strings.Contains(got, "pr comment 7 ") {
		t.Fatalf("handoff did not post on the worktree's PR #7: %q", got)
	}

	// ateam_task lists the worktree's Taskfile, not the main checkout's.
	if err := os.WriteFile(filepath.Join(wtDir, "Taskfile.yml"), []byte("version: '3'\ntasks:\n  wt-only:\n    desc: only in the worktree\n    cmds:\n      - 'true'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("task"); err == nil {
		text, isErr = execTaskTool(context.Background(), mainDir, json.RawMessage(`{"target":"list","dir":`+dirArg(wtDir)+`}`))
		if isErr || !strings.Contains(text, "wt-only") {
			t.Fatalf("task list with dir: isErr=%v\n%s", isErr, text)
		}
	} else {
		t.Log("task not on PATH; skipped the ateam_task list check")
	}
}

// spec: harness / MCP state acts on the caller's checkout
func TestMCPStateDirRefusesNonCheckout(t *testing.T) {
	// Right: a dir that is not a checkout root is refused before any read or write. Wrong: it is used
	// as the root, so the cache, a lease or a forge post lands outside this repository's checkouts.
	mainDir, wtDir, ghLog := newWorktreeRepo(t)
	sub := filepath.Join(wtDir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", other).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	lease := writeLease(t, wtDir, "sess-534")
	mainCache, wtCache := readFile(t, state.CacheFilePath(mainDir)), readFile(t, state.CacheFilePath(wtDir))
	for name, d := range map[string]string{"subdirectory": sub, "other repository": other, "missing": filepath.Join(mainDir, "nope")} {
		for _, raw := range []string{
			`{"action":"handoff","agent":"claude","goal":"g","dir":` + dirArg(d) + `}`,
			`{"action":"pickup","dir":` + dirArg(d) + `}`,
		} {
			text, isErr := stateCall(mainDir, raw)
			if !isErr || !strings.Contains(text, "dir ") {
				t.Errorf("%s: isErr=%v, text %q", name, isErr, text)
			}
		}
		text, isErr := execTaskTool(context.Background(), mainDir, json.RawMessage(`{"target":"list","dir":`+dirArg(d)+`}`))
		if !isErr || !strings.Contains(text, "dir ") {
			t.Errorf("%s task: isErr=%v, text %q", name, isErr, text)
		}
		if _, err := os.Stat(filepath.Join(d, ".ateam")); err == nil {
			t.Errorf("%s: a cache was created in the refused dir", name)
		}
	}
	if !bytes.Equal(readFile(t, state.CacheFilePath(mainDir)), mainCache) || !bytes.Equal(readFile(t, state.CacheFilePath(wtDir)), wtCache) {
		t.Fatal("a refused dir changed a checkout's cache")
	}
	if !bytes.Equal(readFile(t, state.WriterLeasePath(wtDir)), lease) {
		t.Fatal("a refused dir changed the worktree's writer lease")
	}
	if got := readFile(t, ghLog); len(got) != 0 {
		t.Fatalf("a refused dir reached the forge: %q", got)
	}
}

// spec: harness / MCP state acts on the caller's checkout
func TestMCPHandoffRefusedWhenLeaseIsInAnotherCheckout(t *testing.T) {
	// Right: without dir, a caller whose own lease is only in the worktree gets a refused handoff
	// naming it, and a warning on pickup. Wrong: the handoff silently lands in claude@main (#534).
	// The lease was last seen 15 minutes ago, past the 10-minute TTL: hooks refresh it only at prompt
	// and turn end, so a handoff at the end of a long turn meets exactly this lease (live check, #534).
	mainDir, wtDir, ghLog := newWorktreeRepo(t)
	lease := writeLeaseSeen(t, wtDir, "sess-534", time.Now().UTC().Add(-15*time.Minute))
	mainCache := readFile(t, state.CacheFilePath(mainDir))
	// git records the worktree by its resolved path (/private/var on macOS), and the message names that.
	wtDir, err := filepath.EvalSymlinks(wtDir)
	if err != nil {
		t.Fatal(err)
	}

	text, isErr := stateCall(mainDir, `{"action":"handoff","agent":"claude","goal":"Misfiled goal"}`)
	if !isErr || !strings.Contains(text, `"dir": `+dirArg(wtDir)) {
		t.Fatalf("handoff without dir: isErr=%v, text %q", isErr, text)
	}
	if !bytes.Equal(readFile(t, state.CacheFilePath(mainDir)), mainCache) {
		t.Fatal("refused handoff changed the main checkout's cache")
	}
	if !bytes.Equal(readFile(t, state.WriterLeasePath(wtDir)), lease) {
		t.Fatal("refused handoff changed the worktree's lease")
	}
	if got := readFile(t, ghLog); len(got) != 0 {
		t.Fatalf("refused handoff reached the forge: %q", got)
	}

	text, isErr = stateCall(mainDir, `{"action":"pickup"}`)
	if isErr || !strings.Contains(text, "branch=main ") || !strings.Contains(text, "WARNING: this session's writer lease is in "+wtDir) {
		t.Fatalf("pickup without dir: isErr=%v\n%s", isErr, text)
	}

	// dir naming the server's own checkout overrides the guard.
	text, isErr = stateCall(mainDir, `{"action":"handoff","agent":"claude","goal":"Main goal","dir":`+dirArg(mainDir)+`}`)
	if isErr {
		t.Fatalf("handoff with dir=main refused: %s", text)
	}
	if st, err := state.Load(mainDir); err != nil || st.Handoffs["claude@main"] == nil || st.Handoffs["claude@main"].Goal != "Main goal" {
		t.Fatalf("handoff with dir=main not saved in claude@main: %v", err)
	}
}

// spec: harness / MCP state acts on the caller's checkout
func TestMCPNoLeaseGuardWithoutASingleOtherCheckout(t *testing.T) {
	// The guard fires only when exactly one other checkout holds the caller's own lease.
	// inWorktree roots the server in the linked worktree, so the main checkout, listed first, is the
	// "other" checkout: two leases must still be ambiguous rather than name it.
	cases := map[string]struct {
		inWorktree bool
		seed       func(t *testing.T, mainDir, wtDir string)
	}{
		"lease only in the server's checkout": {false, func(t *testing.T, mainDir, _ string) { writeLease(t, mainDir, "sess-534") }},
		"lease in both checkouts, server in the worktree": {true, func(t *testing.T, mainDir, wtDir string) {
			writeLease(t, mainDir, "sess-534")
			writeLease(t, wtDir, "sess-534")
		}},
		"another session's lease in the worktree": {false, func(t *testing.T, _, wtDir string) { writeLease(t, wtDir, "sess-other") }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			mainDir, wtDir, _ := newWorktreeRepo(t)
			tc.seed(t, mainDir, wtDir)
			root := mainDir
			if tc.inWorktree {
				root = wtDir
			}
			text, isErr := stateCall(root, `{"action":"pickup"}`)
			if isErr || strings.Contains(text, "WARNING: this session's writer lease") {
				t.Fatalf("pickup: isErr=%v\n%s", isErr, text)
			}
			text, isErr = stateCall(root, `{"action":"handoff","agent":"claude","goal":"Here","post":false,"force":true}`)
			if isErr {
				t.Fatalf("handoff refused: %s", text)
			}
		})
	}
}

// spec: harness / MCP state acts on the caller's checkout
func TestMCPStateDirRefusesReusedWorktreePath(t *testing.T) {
	// Right: after the linked worktree is moved with a plain rename and an unrelated repository is created
	// at its old, still-registered path, both tools refuse that path before any read, write or task run,
	// and that repository's lease is not this session's checkout. Wrong (R1): the stale registration
	// admits it, so mode writes its cache and ateam_task runs its Taskfile.
	mainDir, wtDir, ghLog := newWorktreeRepo(t)
	if err := os.Rename(wtDir, wtDir+"-moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(wtDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", "-b", "main", wtDir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	marker := filepath.Join(wtDir, "probe.marker")
	if err := os.WriteFile(filepath.Join(wtDir, "Taskfile.yml"), []byte("version: '3'\ntasks:\n  probe:\n    cmds:\n      - touch probe.marker\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lease := writeLease(t, wtDir, "sess-534")

	text, isErr := stateCall(mainDir, `{"action":"mode","mode":"off","dir":`+dirArg(wtDir)+`}`)
	if !isErr || !strings.Contains(text, "dir ") {
		t.Fatalf("mode with the reused path: isErr=%v, text %q", isErr, text)
	}
	text, isErr = execTaskTool(context.Background(), mainDir, json.RawMessage(`{"target":"probe","dir":`+dirArg(wtDir)+`}`))
	if !isErr || !strings.Contains(text, "dir ") {
		t.Fatalf("task with the reused path: isErr=%v, text %q", isErr, text)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("the unrelated repository's task ran: %v", err)
	}
	if _, err := os.Stat(state.CacheFilePath(wtDir)); !os.IsNotExist(err) {
		t.Fatalf("a cache was written in the unrelated repository: %v", err)
	}
	if !bytes.Equal(readFile(t, state.WriterLeasePath(wtDir)), lease) {
		t.Fatal("the unrelated repository's lease changed")
	}

	// Its lease names this session but is not in a checkout of this repository: no guard.
	text, isErr = stateCall(mainDir, `{"action":"pickup"}`)
	if isErr || strings.Contains(text, "WARNING: this session's writer lease") {
		t.Fatalf("pickup counted the unrelated repository's lease: isErr=%v\n%s", isErr, text)
	}
	if _, err := os.Stat(state.CacheFilePath(wtDir)); !os.IsNotExist(err) {
		t.Fatalf("pickup wrote a cache into the unrelated repository: %v", err)
	}
	text, isErr = stateCall(mainDir, `{"action":"handoff","agent":"claude","goal":"Main goal","post":false}`)
	if isErr {
		t.Fatalf("handoff refused on the unrelated repository's lease: %s", text)
	}
	if got := string(readFile(t, ghLog)); strings.Contains(got, "pr comment") {
		t.Fatalf("post:false handoff posted a PR comment: %q", got)
	}
}

// spec: harness / MCP state acts on the caller's checkout
func TestMCPStateDirAcceptsSymlinkAlias(t *testing.T) {
	// A symlink to the linked worktree names the same checkout and is accepted.
	mainDir, wtDir, _ := newWorktreeRepo(t)
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(wtDir, alias); err != nil {
		t.Fatal(err)
	}
	text, isErr := stateCall(mainDir, `{"action":"pickup","dir":`+dirArg(alias)+`}`)
	if isErr || !strings.Contains(text, "branch=claude/x ") {
		t.Fatalf("pickup with a symlink alias: isErr=%v\n%s", isErr, text)
	}
}
