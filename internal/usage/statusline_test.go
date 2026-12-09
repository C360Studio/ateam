package usage

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// isolateHome points the user cache directory (lock files, status line cache) at a fresh directory on macOS and
// Linux, so tests never touch the developer's own.
func isolateHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	// Registered after Setenv, so it runs before the environment is restored and the directory removed (#765).
	t.Cleanup(func() {
		if !appendsSettled(3 * time.Second) {
			t.Error("a status line append is still running after the test: it would write once HOME is restored")
		}
	})
	return home
}

// appendsSettled reports whether every logPayload goroutine has ended within wait.
func appendsSettled(wait time.Duration) bool {
	done := make(chan struct{})
	go func() { appending.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(wait):
		return false
	}
}

const testExe = "/opt/ateam bin/it's/ateam"

// Expected bytes written by hand from design D2/D3 (not from the code): the state is base64url of
// {"v":1,"file":"present","statusline":"absent"}, the executable is single-quoted with ' written '\”, and the member
// is appended after the last value in two-space form.
//
// spec: harness / Claude Code status line wrapper
func TestInstallWritesTheDocumentedForm(t *testing.T) {
	in := []byte("{\"theme\": \"dark\"}")
	out, already, err := installEdit(in, true, testExe)
	if err != nil || already {
		t.Fatalf("installEdit = %v, %v", already, err)
	}
	want := "{\"theme\": \"dark\",\n  \"statusLine\": {\n    \"type\": \"command\",\n    \"command\": " +
		`"'/opt/ateam bin/it'\\''s/ateam' statusline run --state eyJ2IjoxLCJmaWxlIjoicHJlc2VudCIsInN0YXR1c2xpbmUiOiJhYnNlbnQifQ"` +
		"\n  }}"
	if string(out) != want {
		t.Fatalf("install wrote\n%s\nwant\n%s", out, want)
	}
	// No HTML escaping: Claude Code's JSON.stringify writes & < > as they are, so a rewrite keeps the wrapper's bytes.
	amp, _, _ := installEdit([]byte(`{}`), true, "/a&b<c>")
	if !bytes.Contains(amp, []byte(`"'/a&b<c>' statusline run`)) {
		t.Fatalf("HTML-escaped executable: %s", amp)
	}
	created, _, err := installEdit(nil, false, "/a")
	wantCreated := "{\n  \"statusLine\": {\n    \"type\": \"command\",\n    \"command\": " +
		`"'/a' statusline run --state eyJ2IjoxLCJmaWxlIjoiYWJzZW50Iiwic3RhdHVzbGluZSI6ImFic2VudCJ9"` + "\n  }\n}\n"
	if err != nil || string(created) != wantCreated {
		t.Fatalf("created file\n%s\nwant\n%s (%v)", created, wantCreated, err)
	}
}

// Law: uninstall(install(f)) == f byte for byte, and install(install(f)) == install(f), for every insertion shape.
//
// spec: harness / Claude Code status line wrapper
func TestInstallUninstallRoundTrip(t *testing.T) {
	cases := map[string]string{
		"empty object":      `{}`,
		"empty multiline":   "{\n}\n",
		"no status line":    "{\n  \"theme\": \"dark\",\n  \"model\": \"opus\"\n}\n",
		"with padding":      "{\n  \"statusLine\": {\n    \"type\": \"command\",\n    \"command\": \"~/sl.sh\",\n    \"padding\": 2,\n    \"refreshInterval\": 5\n  },\n  \"theme\": \"dark\"\n}\n",
		"crlf":              "{\r\n  \"theme\": \"dark\",\r\n  \"statusLine\": {\"type\": \"command\", \"command\": \"echo hi\"}\r\n}\r\n",
		"escaped literal":   `{"statusLine":{"type":"command","command":"echo \u0061"}}`,
		"quotes and dollar": `{"statusLine":{"command":"printf '%s\\n' \"$HOME\"\nexit 0","type":"command"}}`,
		"status line first": `{"statusLine": {"type": "command", "command": "x"}, "a": [1, {"b": "}"}]}`,
	}
	for name, before := range cases {
		t.Run(name, func(t *testing.T) {
			isolateHome(t)
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(before), 0o644); err != nil {
				t.Fatal(err)
			}
			if changed, err := InstallStatusLine(path, testExe); err != nil || !changed {
				t.Fatalf("install: changed=%v err=%v", changed, err)
			}
			once, _ := os.ReadFile(path)
			if bytes.Equal(once, []byte(before)) {
				t.Fatal("install changed nothing")
			}
			if changed, err := InstallStatusLine(path, testExe); err != nil || changed {
				t.Fatalf("second install: changed=%v err=%v", changed, err)
			}
			if twice, _ := os.ReadFile(path); !bytes.Equal(twice, once) {
				t.Fatalf("install twice differs from once:\n%s\n%s", once, twice)
			}
			if err := UninstallStatusLine(path); err != nil {
				t.Fatalf("uninstall: %v\n%s", err, once)
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(after, []byte(before)) {
				t.Fatalf("round trip\n got %q\nwant %q", after, before)
			}
			if info, _ := os.Stat(path); info.Mode().Perm() != 0o644 {
				t.Fatalf("mode = %v, want 0644 kept", info.Mode().Perm())
			}
		})
	}
}

// The wrapper's run state carries the original literal, so the escaped spelling comes back, and the command run is
// the decoded string.
//
// spec: harness / Claude Code status line wrapper
func TestWrapperStateCarriesRawLiteral(t *testing.T) {
	out, _, err := installEdit([]byte(`{"statusLine":{"type":"command","command":"echo \u0061"}}`), true, "/a")
	if err != nil {
		t.Fatal(err)
	}
	_, _, ms, _ := objectMembers(out)
	_, _, cmd, err := commandSpan(out[ms[0].valStart:ms[0].valEnd])
	if err != nil {
		t.Fatal(err)
	}
	exe, s, ok := parseWrapper(cmd)
	if !ok || exe != "/a" || s.Raw != `"echo \u0061"` || s.File != statePresent || s.StatusLine != statePresent {
		t.Fatalf("parseWrapper = %q %+v %v", exe, s, ok)
	}
	if c, err := s.command(); err != nil || c != "echo a" {
		t.Fatalf("command = %q, %v", c, err)
	}
}

// spec: harness / Claude Code status line wrapper
func TestInstallCreatesAndUninstallRemovesMissingFile(t *testing.T) {
	isolateHome(t)
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	if _, err := InstallStatusLine(path, testExe); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("created file: %v %v", info, err)
	}
	if err := UninstallStatusLine(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file install created still exists: %v", err)
	}

	// The user added a setting after install: uninstall keeps the file and their setting, removing only the member.
	if _, err := InstallStatusLine(path, testExe); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	edited := bytes.Replace(data, []byte("\n  }\n}\n"), []byte("\n  },\n  \"x\": 1\n}\n"), 1)
	if err := os.WriteFile(path, edited, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := UninstallStatusLine(path); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "{\n  \"x\": 1\n}\n" {
		t.Fatalf("after uninstall %q", got)
	}
}

// spec: harness / Claude Code status line wrapper
func TestUninstallKeepsUnrelatedLaterEdits(t *testing.T) {
	isolateHome(t)
	path := filepath.Join(t.TempDir(), "settings.json")
	before := "{\n  \"theme\": \"dark\",\n  \"statusLine\": {\"type\": \"command\", \"command\": \"sl\", \"padding\": 1}\n}\n"
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallStatusLine(path, testExe); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if err := os.WriteFile(path, bytes.Replace(data, []byte(`"dark"`), []byte(`"light"`), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := UninstallStatusLine(path); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(before, `"dark"`, `"light"`, 1)
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

// Each refusal writes nothing: the file is byte-identical afterwards.
//
// spec: harness / Claude Code status line wrapper
func TestUninstallRefusesChangedStatusLine(t *testing.T) {
	present := "{\"statusLine\": {\"type\": \"command\", \"command\": \"sl\", \"padding\": 1}}"
	cases := []struct {
		name, before string
		edit         func(installed string) string
		want         string
	}{
		{"command replaced", present, func(s string) string {
			i := strings.Index(s, `"command": "`) + len(`"command": "`)
			return s[:i] + `my-own` + s[strings.Index(s[i:], `"`)+i:]
		}, "not ateam's wrapper"},
		{"padding changed", present, func(s string) string { return strings.Replace(s, `"padding": 1`, `"padding": 3`, 1) }, "changed since install"},
		{"member added to inserted object", `{}`, func(s string) string {
			return strings.Replace(s, `"type": "command",`, `"type": "command", "padding": 2,`, 1)
		}, "changed since install"},
		{"command re-escaped", `{}`, func(s string) string { return strings.Replace(s, `statusline run`, `statusline\u0020run`, 1) }, "rewritten since install"},
		{"no status line", `{}`, func(string) string { return `{"a": 1}` }, "nothing to uninstall"},
		{"not an object", `{}`, func(string) string { return `[1]` }, "not a JSON object"},
		{"invalid JSON", `{}`, func(string) string { return `{"a": ` }, "not valid JSON"},
		{"duplicate statusLine", `{}`, func(s string) string {
			return strings.Replace(s, "{\n  \"statusLine\"", "{\"statusLine\": 1,\n  \"statusLine\"", 1)
		}, "more than once"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolateHome(t)
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(tc.before), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := InstallStatusLine(path, testExe); err != nil {
				t.Fatal(err)
			}
			installed, _ := os.ReadFile(path)
			edited := tc.edit(string(installed))
			if err := os.WriteFile(path, []byte(edited), 0o600); err != nil {
				t.Fatal(err)
			}
			err := UninstallStatusLine(path)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("uninstall err = %v, want %q", err, tc.want)
			}
			if got, _ := os.ReadFile(path); string(got) != edited {
				t.Fatalf("refusal wrote the file:\n%s", got)
			}
		})
	}
}

// spec: harness / Claude Code status line wrapper
func TestEditRefusesFileChangedBeforeFinalCheck(t *testing.T) {
	isolateHome(t)
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"a": 1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	other := []byte(`{"a": 2}`)
	beforeSettingsReplace = func() { _ = os.WriteFile(path, other, 0o600) }
	t.Cleanup(func() { beforeSettingsReplace = nil })
	if _, err := InstallStatusLine(path, testExe); err == nil || !strings.Contains(err.Error(), "changed while ateam was editing") {
		t.Fatalf("install err = %v", err)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, other) {
		t.Fatalf("file = %s, want the other writer's %s", got, other)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("temporary file left behind: %v", entries)
	}
}

// spec: harness / Claude Code status line wrapper
func TestInstallThroughSymlinkKeepsLink(t *testing.T) {
	isolateHome(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", "settings.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	before := []byte("{\n  \"theme\": \"dark\"\n}\n")
	if err := os.WriteFile(target, before, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "settings.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		run       func() error
		installed bool // the target holds the wrapper after this step, else exactly the original bytes
	}{
		{func() error { _, err := InstallStatusLine(link, testExe); return err }, true},
		{func() error { return UninstallStatusLine(link) }, false},
	}
	for i, step := range steps {
		if err := step.run(); err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(target)
		if step.installed != bytes.Contains(got, []byte("statusline run")) || step.installed == bytes.Equal(got, before) {
			t.Fatalf("step %d target: %s", i, got)
		}
		if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("settings link replaced by a file: %v %v", info, err)
		}
	}
	if got, _ := os.ReadFile(target); !bytes.Equal(got, before) {
		t.Fatalf("target = %q", got)
	}
}

// A reinstall after the binary moved points the wrapper at the new path and still round-trips.
//
// spec: harness / Claude Code status line wrapper
func TestReinstallAfterBinaryMoved(t *testing.T) {
	isolateHome(t)
	path := filepath.Join(t.TempDir(), "settings.json")
	before := `{"statusLine": {"type": "command", "command": "sl"}}`
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallStatusLine(path, "/old/ateam"); err != nil {
		t.Fatal(err)
	}
	if changed, err := InstallStatusLine(path, "/new/ateam"); err != nil || !changed {
		t.Fatalf("reinstall: %v %v", changed, err)
	}
	if got, _ := os.ReadFile(path); !bytes.Contains(got, []byte(`'/new/ateam' statusline run`)) {
		t.Fatalf("wrapper not moved: %s", got)
	}
	if err := UninstallStatusLine(path); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != before {
		t.Fatalf("got %s", got)
	}
}

// spec: harness / Claude Code status line wrapper
func TestInstallRefusesUnusableSettings(t *testing.T) {
	cases := map[string]string{
		"no command":         `{"statusLine": {"type": "command"}}`,
		"command not string": `{"statusLine": {"type": "command", "command": 1}}`,
		"status line array":  `{"statusLine": []}`,
		"empty file":         ``,
	}
	for name, in := range cases {
		if _, _, err := installEdit([]byte(in), true, testExe); err == nil {
			t.Errorf("%s: install accepted %q", name, in)
		}
	}
}

// spec: harness / Claude Code status line wrapper
func TestParseWrapperRejectsForeignCommands(t *testing.T) {
	good := wrapperCommand("/a b/c'd", wrapState{V: 1, File: statePresent, StatusLine: stateAbsent})
	if _, _, ok := parseWrapper(good); !ok {
		t.Fatalf("own wrapper rejected: %s", good)
	}
	for _, cmd := range []string{
		"/a/ateam statusline run --state eyJ2IjoxLCJmaWxlIjoicHJlc2VudCIsInN0YXR1c2xpbmUiOiJhYnNlbnQifQ", // unquoted exe
		"'/a' statusline run --state eyJ2IjoyLCJmaWxlIjoicHJlc2VudCIsInN0YXR1c2xpbmUiOiJhYnNlbnQifQ",     // v 2
		"'/a' statusline run --state e30",                   // {}
		"'/a' statusline run --state !!",                    // not base64url
		"'/a'b' statusline run --state x",                   // bad quoting
		good + " ; rm -rf ~",                                // trailing text
		"echo hi",                                           // a user command
		strings.Replace(good, "statusline run", "x run", 1), // other subcommand
	} {
		if _, _, ok := parseWrapper(cmd); ok {
			t.Errorf("parseWrapper accepted %q", cmd)
		}
	}
	for _, s := range []wrapState{
		{V: 1, File: statePresent, StatusLine: statePresent},                       // no raw or sha
		{V: 1, Raw: `"x"`, SHA: "ab", File: statePresent, StatusLine: stateAbsent}, // command for absent
		{V: 1, Raw: `"x"`, SHA: "ab", File: stateAbsent, StatusLine: statePresent}, // status line in absent file
		{V: 1, File: "gone", StatusLine: stateAbsent},                              // unknown flag
	} {
		if _, err := decodeState(s.encode()); err == nil {
			t.Errorf("decodeState accepted %+v", s)
		}
	}
}

// A settings symlink stays a link whether its target exists or not (review R1 on PR #753): install writes through
// the chain to the final target, and uninstall restores that target, absolute or relative, direct or chained.
//
// spec: harness / Claude Code status line wrapper
func TestInstallKeepsDanglingAndChainedSymlinks(t *testing.T) {
	cases := []struct {
		name       string
		linkTo     func(dir string) string // the settings.json link's content
		existing   bool                    // the final target exists before install
		finalRel   string                  // the final target, relative to dir
		chainExtra bool                    // settings.json -> middle -> final
	}{
		{"dangling absolute", func(d string) string { return filepath.Join(d, "real", "settings.json") }, false, "real/settings.json", false},
		{"dangling relative", func(string) string { return "real/settings.json" }, false, "real/settings.json", false},
		{"chain to existing", func(string) string { return "middle.json" }, true, "real/settings.json", true},
		{"chain to dangling", func(string) string { return "middle.json" }, false, "real/settings.json", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolateHome(t)
			dir := t.TempDir()
			final := filepath.Join(dir, tc.finalRel)
			if err := os.MkdirAll(filepath.Dir(final), 0o700); err != nil {
				t.Fatal(err)
			}
			before := []byte("{\n  \"theme\": \"dark\"\n}\n")
			if tc.existing {
				if err := os.WriteFile(final, before, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.chainExtra {
				if err := os.Symlink("real/settings.json", filepath.Join(dir, "middle.json")); err != nil {
					t.Fatal(err)
				}
			}
			link := filepath.Join(dir, "settings.json")
			if err := os.Symlink(tc.linkTo(dir), link); err != nil {
				t.Fatal(err)
			}
			isLink := func(p string) bool { info, err := os.Lstat(p); return err == nil && info.Mode()&os.ModeSymlink != 0 }
			if _, err := InstallStatusLine(link, testExe); err != nil {
				t.Fatal(err)
			}
			if !isLink(link) || (tc.chainExtra && !isLink(filepath.Join(dir, "middle.json"))) {
				t.Fatal("install replaced a link with a file")
			}
			if got, err := os.ReadFile(final); err != nil || !bytes.Contains(got, []byte("statusline run")) {
				t.Fatalf("final target after install: %q %v", got, err)
			}
			if err := UninstallStatusLine(link); err != nil {
				t.Fatal(err)
			}
			if !isLink(link) {
				t.Fatal("uninstall replaced the link")
			}
			got, err := os.ReadFile(final)
			if tc.existing && !bytes.Equal(got, before) || !tc.existing && !os.IsNotExist(err) {
				t.Fatalf("final target after uninstall: %q %v", got, err)
			}
		})
	}
}

// A link through a directory symlink followed by '..' (review round 2, R1 on PR #753) names the file the operating
// system reaches, not the lexically cleaned path: settings.json -> alias/../target.json with alias -> real/child is
// real/target.json. The expected target is written by hand; the unrelated ./target.json and every link stay unchanged.
//
// spec: harness / Claude Code status line wrapper
func TestInstallFollowsDirectorySymlinkBeforeDotDot(t *testing.T) {
	cases := []struct {
		name     string
		existing bool // real/target.json exists before install
		hop      bool // settings.json -> hop.json -> alias/../target.json
	}{
		{"existing target", true, false},
		{"absent target", false, false},
		{"existing target through a chain", true, true},
		{"absent target through a chain", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolateHome(t)
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "real", "child"), 0o700); err != nil {
				t.Fatal(err)
			}
			before := []byte("{\n  \"theme\": \"original\"\n}\n")
			unrelated := filepath.Join(dir, "target.json")
			actual := filepath.Join(dir, "real", "target.json")
			for _, f := range []string{unrelated, actual} {
				if f == actual && !tc.existing {
					continue
				}
				if err := os.WriteFile(f, before, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			links := map[string]string{filepath.Join(dir, "alias"): "real/child"}
			link := filepath.Join(dir, "settings.json")
			if tc.hop {
				links[filepath.Join(dir, "hop.json")] = "alias/../target.json"
				links[link] = "hop.json"
			} else {
				links[link] = "alias/../target.json"
			}
			for l, to := range links {
				if err := os.Symlink(to, l); err != nil {
					t.Fatal(err)
				}
			}
			unchanged := func(when string) {
				t.Helper()
				if got, _ := os.ReadFile(unrelated); !bytes.Equal(got, before) {
					t.Fatalf("%s: unrelated ./target.json changed: %q", when, got)
				}
				for l, to := range links {
					if got, err := os.Readlink(l); err != nil || got != to {
						t.Fatalf("%s: link %s = %q %v, want %q", when, l, got, err, to)
					}
				}
			}
			if _, err := InstallStatusLine(link, testExe); err != nil {
				t.Fatal(err)
			}
			unchanged("install")
			if got, err := os.ReadFile(actual); err != nil || !bytes.Contains(got, []byte("statusline run")) {
				t.Fatalf("real/target.json after install: %q %v", got, err)
			}
			if err := UninstallStatusLine(link); err != nil {
				t.Fatal(err)
			}
			unchanged("uninstall")
			got, err := os.ReadFile(actual)
			if tc.existing && !bytes.Equal(got, before) || !tc.existing && !os.IsNotExist(err) {
				t.Fatalf("real/target.json after uninstall: %q %v", got, err)
			}
		})
	}
}

// A link whose target directory does not exist, a link loop, or a dangling link naming no file is refused without
// writing.
//
// spec: harness / Claude Code status line wrapper
func TestInstallRefusesUnresolvableSymlink(t *testing.T) {
	isolateHome(t)
	dir := t.TempDir()
	missingDir := filepath.Join(dir, "settings.json")
	if err := os.Symlink(filepath.Join(dir, "no-such-dir", "settings.json"), missingDir); err != nil {
		t.Fatal(err)
	}
	loop := filepath.Join(dir, "loop.json")
	if err := os.Symlink("loop.json", loop); err != nil {
		t.Fatal(err)
	}
	// Dangling links whose last component names no file: refused rather than guessed.
	dotdot := filepath.Join(dir, "dotdot.json")
	if err := os.Symlink("gone/..", dotdot); err != nil {
		t.Fatal(err)
	}
	slash := filepath.Join(dir, "slash.json")
	if err := os.Symlink("gone/", slash); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{missingDir, loop, dotdot, slash} {
		if _, err := InstallStatusLine(p, testExe); err == nil {
			t.Errorf("install through %s succeeded", filepath.Base(p))
		}
		if info, err := os.Lstat(p); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("%s no longer a link", filepath.Base(p))
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "no-such-dir")); !os.IsNotExist(err) {
		t.Fatal("install created the link target's directory")
	}
}
