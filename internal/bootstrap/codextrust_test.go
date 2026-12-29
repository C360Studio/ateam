package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// spec: openspec/specs/harness/spec.md#Requirement: Doctor reports Codex project hook trust
func TestCodexHookTrust(t *testing.T) {
	trust := func(path string, events ...string) string {
		var b strings.Builder
		for _, e := range events {
			b.WriteString("[hooks.state.\"" + path + ":" + e + ":0:0\"]\ntrusted_hash = \"sha256:00\"\n")
		}
		return b.String()
	}
	all := []string{"session_start", "user_prompt_submit", "pre_compact", "stop"}
	const advice = "; run codex in this checkout and approve the project hooks"
	for _, tc := range []struct {
		name        string
		config      func(hooksPath string) *string // nil: no config.toml
		hooks       string                         // replaces .codex/hooks.json when set
		userScope   bool
		wantStatus  string
		wantMissing string // "": no warning
	}{
		{name: "all four events trusted", config: func(p string) *string { return ptr(trust(p, all...)) }, wantStatus: "trusted"},
		{name: "no trust entries", config: func(string) *string { return ptr("model = \"o4\"\n") },
			wantStatus: "untrusted", wantMissing: "session_start, user_prompt_submit, pre_compact, stop"},
		{name: "partial trust", config: func(p string) *string { return ptr(trust(p, "session_start", "stop")) },
			wantStatus: "untrusted", wantMissing: "user_prompt_submit, pre_compact"},
		{name: "only an unrelated checkout trusted",
			config: func(p string) *string {
				main := strings.Replace(p, string(filepath.Separator)+".codex", string(filepath.Separator)+"main"+string(filepath.Separator)+".codex", 1)
				return ptr(trust(main, all...))
			},
			wantStatus: "untrusted", wantMissing: "session_start, user_prompt_submit, pre_compact, stop"},
		{name: "event name as a prefix of another key", config: func(p string) *string {
			return ptr(trust(p, "session_start_extra", "user_prompt_submit", "pre_compact", "stop"))
		}, wantStatus: "untrusted", wantMissing: "session_start"},
		{name: "no config file", config: func(string) *string { return nil }, wantStatus: "not checked: no "},
		{name: "invalid TOML", config: func(string) *string { return ptr("[hooks.state\n") }, wantStatus: "not checked: "},
		{name: "codex hooks only at user scope", hooks: `{}`, userScope: true,
			config: func(string) *string { return ptr("") }, wantStatus: "not checked: .codex/hooks.json does not carry the ateam hooks"},
		{name: "codex hooks failing", hooks: `{}`,
			config: func(string) *string { return ptr("") }, wantStatus: "not checked: .codex/hooks.json does not carry the ateam hooks"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, home, codexHome := t.TempDir(), t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("CODEX_HOME", codexHome)
			t.Setenv(hookScopeEnv, "")
			if _, err := InitRepo(context.Background(), dir, Options{}); err != nil {
				t.Fatalf("InitRepo: %v", err)
			}
			if tc.hooks != "" {
				projectHooks, err := os.ReadFile(filepath.Join(dir, ".codex", "hooks.json"))
				if err != nil {
					t.Fatal(err)
				}
				writeFiles(t, dir, map[string]string{".codex/hooks.json": tc.hooks})
				if tc.userScope {
					t.Setenv(hookScopeEnv, "user")
					writeFiles(t, home, map[string]string{".codex/hooks.json": string(projectHooks)})
				}
			}
			hooksPath := filepath.Join(dir, ".codex", "hooks.json")
			if c := tc.config(hooksPath); c != nil {
				writeFiles(t, codexHome, map[string]string{"config.toml": *c})
			}

			status, warnings := CodexHookTrust(dir)
			if !strings.HasPrefix(status, tc.wantStatus) || (!strings.HasPrefix(tc.wantStatus, "not checked") && status != tc.wantStatus) {
				t.Fatalf("status = %q, want %q", status, tc.wantStatus)
			}
			var want []string
			if tc.wantMissing != "" {
				want = []string{".codex/hooks.json: Codex has not trusted " + tc.wantMissing + " for " + hooksPath + advice}
			}
			if !reflect.DeepEqual(warnings, want) {
				t.Fatalf("warnings = %q, want %q", warnings, want)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Doctor reports Codex project hook trust
func TestCodexHookTrustLinkedWorktree(t *testing.T) {
	// Correct: in a linked worktree, codex's keys under the main checkout's .codex/hooks.json count (#529).
	// Wrong: only the worktree's own path is read, so a worktree of a trusted checkout reads untrusted.
	base, err := filepath.EvalSymlinks(t.TempDir()) // macOS /var -> /private/var: one spelling for keys and git
	if err != nil {
		t.Fatal(err)
	}
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	trust := func(path string, events ...string) string {
		var b strings.Builder
		for _, e := range events {
			b.WriteString("[hooks.state.\"" + path + "/.codex/hooks.json:" + e + ":0:0\"]\ntrusted_hash = \"sha256:00\"\n")
		}
		return b.String()
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv(hookScopeEnv, "")
	mainDir := filepath.Join(base, "main")
	if err := os.MkdirAll(mainDir, 0o755); err != nil {
		t.Fatal(err)
	}
	git(mainDir, "init", "-q", "-b", "main")
	git(mainDir, "commit", "-q", "--allow-empty", "-m", "c1")
	wt := filepath.Join(mainDir, ".worktrees", "wt")
	git(mainDir, "worktree", "add", "-q", "-b", "claude/x", wt)
	broken := filepath.Join(mainDir, ".worktrees", "broken")
	git(mainDir, "worktree", "add", "-q", "-b", "claude/y", broken)
	// A worktree whose commondir cannot be read has no known main checkout: only its own path counts.
	if err := os.Remove(filepath.Join(mainDir, ".git", "worktrees", "broken", "commondir")); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{mainDir, wt, broken} {
		if _, err := InitRepo(context.Background(), dir, Options{}); err != nil {
			t.Fatalf("InitRepo %s: %v", dir, err)
		}
	}
	all := []string{"session_start", "user_prompt_submit", "pre_compact", "stop"}
	for _, tc := range []struct {
		name, root, config, wantStatus, wantMissing string
	}{
		{"main checkout's keys, seen from the worktree", wt, trust(mainDir, all...), "trusted", ""},
		{"worktree's own keys", wt, trust(wt, all...), "trusted", ""},
		{"events split across both paths", wt, trust(mainDir, "session_start", "user_prompt_submit") + trust(wt, "pre_compact", "stop"), "trusted", ""},
		{"main checkout partly trusted", wt, trust(mainDir, "session_start", "user_prompt_submit", "pre_compact"), "untrusted", "stop"},
		{"neither path", wt, trust(filepath.Join(base, "other"), all...), "untrusted", strings.Join(all, ", ")},
		{"main checkout itself", mainDir, trust(mainDir, all...), "trusted", ""},
		{"unreadable commondir ignores the main checkout", broken, trust(mainDir, all...), "untrusted", strings.Join(all, ", ")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			codexHome := t.TempDir()
			t.Setenv("CODEX_HOME", codexHome)
			writeFiles(t, codexHome, map[string]string{"config.toml": tc.config})
			status, warnings := CodexHookTrust(tc.root)
			var want []string
			if tc.wantMissing != "" {
				want = []string{".codex/hooks.json: Codex has not trusted " + tc.wantMissing + " for " +
					filepath.Join(tc.root, ".codex", "hooks.json") + "; run codex in this checkout and approve the project hooks"}
			}
			if status != tc.wantStatus || !reflect.DeepEqual(warnings, want) {
				t.Fatalf("CodexHookTrust = %q, %q; want %q, %q", status, warnings, tc.wantStatus, want)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Doctor reports Codex project hook trust
func TestCodexConfigPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", "")
	if got, _ := codexConfigPath(); got != filepath.Join(home, ".codex", "config.toml") {
		t.Fatalf("CODEX_HOME unset: %q", got)
	}
	t.Setenv("CODEX_HOME", "/opt/codex")
	if got, _ := codexConfigPath(); got != filepath.Join("/opt/codex", "config.toml") {
		t.Fatalf("CODEX_HOME set: %q", got)
	}
}

// fakeCodex puts a codex on PATH that answers app-server like codex-cli 0.172.0: a notification, the initialize
// reply, then the file $FAKE_CODEX_REPLY as the hooks/list reply (exit 3 when it is empty); it logs what it read to $FAKE_CODEX_LOG.
// With hang set it never answers.
func fakeCodex(t *testing.T, hang bool) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\n[ \"$1\" = app-server ] || exit 64\n"
	if hang {
		script += "exec sleep 30\n"
	} else {
		script += `read -r a; printf '%s\n' "$a" >> "$FAKE_CODEX_LOG"
printf '%s\n' '{"method":"remoteControl/status/changed","params":{"status":"disabled"}}' '{"id":1,"result":{"userAgent":"fake"}}'
read -r a; printf '%s\n' "$a" >> "$FAKE_CODEX_LOG"; read -r a; printf '%s\n' "$a" >> "$FAKE_CODEX_LOG"
[ -s "$FAKE_CODEX_REPLY" ] || exit 3
cat "$FAKE_CODEX_REPLY"
case "$FAKE_CODEX_AFTER" in exit) exit 23 ;; hang) exec sleep 30 ;; esac
cat > /dev/null
`
	}
	writeFiles(t, dir, map[string]string{"codex": script})
	if err := os.Chmod(filepath.Join(dir, "codex"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// codexHookJSON is one hooks/list entry in codex-cli 0.172.0's shape (design.md, Context).
func codexHookJSON(sourcePath, source, snake, camel, command, trust string, enabled bool, index int) string {
	return fmt.Sprintf(`{"key":"%s:%s:0:%d","eventName":"%s","handlerType":"command","command":"%s","async":false,`+
		`"sourcePath":"%s","source":"%s","enabled":%t,"isManaged":false,"currentHash":"sha256:00","trustStatus":"%s"}`,
		sourcePath, snake, index, camel, command, sourcePath, source, enabled, trust)
}

// spec: model-review / Codex reviewer launch under herdr
func TestCodexHookTrustLive(t *testing.T) {
	// Correct: trusted only when codex lists every hook enabled and trusted and an ateam hook for each event, from
	// any source, whatever doctor's file check says; when codex cannot answer, the config read decides.
	// Wrong: a revoked (modified) approval, or a .codex/hooks.json that lost Stop, still launches.
	type ev struct{ snake, camel, event string }
	events := []ev{{"session_start", "sessionStart", "session-start"}, {"user_prompt_submit", "userPromptSubmit", "before-prompt"},
		{"pre_compact", "preCompact", "pre-compact"}, {"stop", "stop", "turn-end"}}
	ateamCmd := func(e ev) string { return "ateam hook --event " + e.event + " --agent codex" }
	reply := func(hooks ...string) string {
		return `{"id":2,"result":{"data":[{"cwd":"x","hooks":[` + strings.Join(hooks, ",") + `],"warnings":[],"errors":[]}]}}` + "\n"
	}
	const noAteamStop = "codex lists no enabled, trusted ateam hook for turn-end"
	for _, tc := range []struct {
		name         string
		hooks        func(project, user string) string // the hooks/list reply line
		hang, noPath bool
		after        string // FAKE_CODEX_AFTER: what the fake does once it has replied (exit 23, or hang)
		dropStop     bool   // remove Stop from the checkout's .codex/hooks.json
		wantStatus   string
		wantWarnings func(project, user string) []string
	}{
		{name: "all four trusted", wantStatus: "trusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events {
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), "trusted", true, i))
			}
			return reply(hs...)
		}},
		{name: "stop approval revoked by an edit", wantStatus: "untrusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events {
				trust := "trusted"
				if e.snake == "stop" {
					trust = "modified"
				}
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), trust, true, i))
			}
			return reply(hs...)
		}, wantWarnings: func(p, _ string) []string {
			return []string{"codex reports hook " + p + ":stop:0:3 as modified", noAteamStop}
		}},
		{name: "session_start never approved", wantStatus: "untrusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events {
				trust := "trusted"
				if e.snake == "session_start" {
					trust = "untrusted"
				}
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), trust, true, i))
			}
			return reply(hs...)
		}, wantWarnings: func(p, _ string) []string {
			return []string{"codex reports hook " + p + ":session_start:0:0 as untrusted", "codex lists no enabled, trusted ateam hook for session-start"}
		}},
		{name: "pre_compact disabled in codex", wantStatus: "untrusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events {
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), "trusted", e.snake != "pre_compact", i))
			}
			return reply(hs...)
		}, wantWarnings: func(p, _ string) []string {
			return []string{"codex reports hook " + p + ":pre_compact:0:2 as disabled and trusted", "codex lists no enabled, trusted ateam hook for pre-compact"}
		}},
		{name: "a team's own hook unapproved", wantStatus: "untrusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events {
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), "trusted", true, i))
			}
			return reply(append(hs, codexHookJSON(p, "project", "stop", "stop", "make lint", "untrusted", true, 9))...)
		}, wantWarnings: func(p, _ string) []string { return []string{"codex reports hook " + p + ":stop:0:9 as untrusted"} }},
		{name: "unknown trust status", wantStatus: "untrusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events {
				trust := "trusted"
				if e.snake == "stop" {
					trust = "pending"
				}
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), trust, true, i))
			}
			return reply(hs...)
		}, wantWarnings: func(p, _ string) []string {
			return []string{"codex reports hook " + p + ":stop:0:3 as pending", noAteamStop}
		}},
		// The real partial-file path: doctor's check fails on this file, so CodexHookTrust reads "not checked";
		// codex lists the three events left (probe in design.md), and the launch must still refuse.
		{name: "hooks file lost Stop", dropStop: true, wantStatus: "untrusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events[:3] {
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), "trusted", true, i))
			}
			return reply(hs...)
		}, wantWarnings: func(string, string) []string { return []string{noAteamStop} }},
		{name: "stop carries only a non-ateam command", wantStatus: "untrusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events[:3] {
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), "trusted", true, i))
			}
			return reply(append(hs, codexHookJSON(p, "project", "stop", "stop", "notify --event turn-end --agent codex", "trusted", true, 3))...)
		}, wantWarnings: func(string, string) []string { return []string{noAteamStop} }},
		{name: "turn-end command under the wrong event", wantStatus: "untrusted", hooks: func(p, _ string) string {
			var hs []string
			for i, e := range events[:3] {
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), "trusted", true, i))
			}
			return reply(append(hs, codexHookJSON(p, "project", "session_start", "sessionStart", ateamCmd(events[3]), "trusted", true, 4))...)
		}, wantWarnings: func(string, string) []string { return []string{noAteamStop} }},
		{name: "ateam hooks at user scope", wantStatus: "trusted", hooks: func(_, u string) string {
			var hs []string
			for i, e := range events {
				hs = append(hs, codexHookJSON(u, "user", e.snake, e.camel, ateamCmd(e), "trusted", true, i))
			}
			return reply(hs...)
		}},
		{name: "events split across project and user", wantStatus: "trusted", hooks: func(p, u string) string {
			var hs []string
			for i, e := range events {
				src, path := "project", p
				if i >= 2 {
					src, path = "user", u
				}
				hs = append(hs, codexHookJSON(path, src, e.snake, e.camel, ateamCmd(e), "trusted", true, i))
			}
			return reply(hs...)
		}},
		{name: "user-scope hook unapproved", wantStatus: "untrusted", hooks: func(p, u string) string {
			var hs []string
			for i, e := range events {
				hs = append(hs, codexHookJSON(p, "project", e.snake, e.camel, ateamCmd(e), "trusted", true, i))
			}
			return reply(append(hs, codexHookJSON(u, "user", "stop", "stop", ateamCmd(events[3]), "untrusted", true, 0))...)
		}, wantWarnings: func(_, u string) []string { return []string{"codex reports hook " + u + ":stop:0:0 as untrusted"} }},
		{name: "folder not trusted lists no hooks", wantStatus: "untrusted", hooks: func(string, string) string { return reply() },
			wantWarnings: func(string, string) []string {
				return []string{"codex lists no enabled, trusted ateam hook for session-start", "codex lists no enabled, trusted ateam hook for before-prompt",
					"codex lists no enabled, trusted ateam hook for pre-compact", noAteamStop}
			}},
		// Codex cannot answer: the config read below (all four keys present) decides, so each reads trusted.
		{name: "method unknown", wantStatus: "trusted", hooks: func(string, string) string {
			return `{"error":{"code":-32600,"message":"Invalid request: unknown variant ` + "`hooks/list`" + `"},"id":2}` + "\n"
		}},
		{name: "config errors", wantStatus: "trusted", hooks: func(string, string) string {
			return `{"id":2,"result":{"data":[{"cwd":"x","hooks":[],"warnings":[],"errors":[{"path":"x","message":"key with no value"}]}]}}` + "\n"
		}},
		{name: "hook without trustStatus", wantStatus: "trusted", hooks: func(p, _ string) string {
			return reply(`{"key":"` + p + `:stop:0:0","eventName":"stop","command":"ateam hook --event turn-end --agent codex","enabled":true}`)
		}},
		{name: "hooks list absent", wantStatus: "trusted", hooks: func(string, string) string {
			return `{"id":2,"result":{"data":[{"cwd":"x","warnings":[],"errors":[]}]}}` + "\n"
		}},
		{name: "hooks list null", wantStatus: "trusted", hooks: func(string, string) string {
			return `{"id":2,"result":{"data":[{"cwd":"x","hooks":null,"warnings":[],"errors":[]}]}}` + "\n"
		}},
		// A reply that codex then fails to finish is a failed exchange: the empty list must not refuse.
		{name: "codex exits nonzero after replying", after: "exit", wantStatus: "trusted", hooks: func(string, string) string { return reply() }},
		{name: "codex hangs after replying", after: "hang", wantStatus: "trusted", hooks: func(string, string) string { return reply() }},
		{name: "reply line not JSON", wantStatus: "trusted", hooks: func(string, string) string { return "hooks: none\n" }},
		{name: "data not a list", wantStatus: "trusted", hooks: func(string, string) string { return `{"id":2,"result":{"data":{}}}` + "\n" }},
		{name: "no directory answered", wantStatus: "trusted", hooks: func(string, string) string { return `{"id":2,"result":{"data":[]}}` + "\n" }},
		{name: "codex exits without answering", wantStatus: "trusted", hooks: func(string, string) string { return "" }},
		{name: "codex not installed", noPath: true, wantStatus: "trusted"},
		{name: "codex never answers", hang: true, wantStatus: "trusted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			home, codexHome, scratch := t.TempDir(), t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("CODEX_HOME", codexHome)
			t.Setenv(hookScopeEnv, "")
			if _, err := InitRepo(context.Background(), dir, Options{}); err != nil {
				t.Fatalf("InitRepo: %v", err)
			}
			project := filepath.Join(dir, ".codex", "hooks.json")
			if tc.dropStop {
				data, err := os.ReadFile(project)
				if err != nil {
					t.Fatal(err)
				}
				var parsed map[string]map[string]any
				if err := json.Unmarshal(data, &parsed); err != nil {
					t.Fatal(err)
				}
				delete(parsed["hooks"], "Stop")
				out, _ := json.Marshal(parsed)
				writeFiles(t, dir, map[string]string{".codex/hooks.json": string(out)})
				if status, _ := CodexHookTrust(dir); !strings.HasPrefix(status, "not checked") {
					t.Fatalf("precondition: CodexHookTrust = %q, want not checked for a file missing Stop", status)
				}
			}
			var cfg strings.Builder
			for _, e := range events {
				cfg.WriteString("[hooks.state.\"" + project + ":" + e.snake + ":0:0\"]\ntrusted_hash = \"sha256:00\"\n")
			}
			writeFiles(t, codexHome, map[string]string{"config.toml": cfg.String()})
			logPath, replyPath := filepath.Join(scratch, "log"), filepath.Join(scratch, "reply")
			t.Setenv("FAKE_CODEX_LOG", logPath)
			t.Setenv("FAKE_CODEX_REPLY", replyPath)
			t.Setenv("FAKE_CODEX_AFTER", tc.after)
			hangs := tc.hang || tc.after == "hang"
			prev := codexAppServerTimeout
			t.Cleanup(func() { codexAppServerTimeout = prev })
			codexAppServerTimeout = time.Minute
			if hangs {
				codexAppServerTimeout = 300 * time.Millisecond
			}
			switch {
			case tc.noPath:
				t.Setenv("PATH", t.TempDir())
			case tc.hang:
				fakeCodex(t, true)
			default:
				fakeCodex(t, false)
				writeFiles(t, scratch, map[string]string{"reply": tc.hooks(project, filepath.Join(codexHome, "hooks.json"))})
			}

			start := time.Now()
			status, warnings := CodexHookTrustLive(context.Background(), dir)
			// Only a hang has a bound: well past any slow start, yet short of the 30 s sleep it must not wait out.
			if elapsed := time.Since(start); hangs && elapsed > 20*time.Second {
				t.Fatalf("took %v; the exchange must end at its deadline", elapsed)
			}
			var want []string
			if tc.wantWarnings != nil {
				want = tc.wantWarnings(project, filepath.Join(codexHome, "hooks.json"))
			}
			if status != tc.wantStatus || !reflect.DeepEqual(warnings, want) {
				t.Fatalf("CodexHookTrustLive = %q, %q; want %q, %q", status, warnings, tc.wantStatus, want)
			}
			// What ateam sent: initialize, initialized, then hooks/list for this checkout's absolute path.
			if tc.name == "all four trusted" {
				log, err := os.ReadFile(logPath)
				if err != nil {
					t.Fatal(err)
				}
				sent := strings.Split(strings.TrimSpace(string(log)), "\n")
				cwds, _ := json.Marshal([]string{dir})
				if len(sent) != 3 || !strings.Contains(sent[0], `"method":"initialize"`) || !strings.Contains(sent[1], `"method":"initialized"`) ||
					!strings.Contains(sent[2], `"method":"hooks/list"`) || !strings.Contains(sent[2], `"cwds":`+string(cwds)) {
					t.Fatalf("sent %q", sent)
				}
			}
		})
	}
}
