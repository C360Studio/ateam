package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/usage"
)

// statuslineHome gives the command a fresh home and cache directory and returns the settings path.
func statuslineHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	return filepath.Join(home, ".claude", "settings.json")
}

// spec: harness / Claude Code status line wrapper
func TestStatuslineInstallRefusedOutsideMacOS(t *testing.T) {
	settings := statuslineHome(t)
	before := []byte(`{"statusLine": {"type": "command", "command": "sl"}}`)
	if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, before, 0o600); err != nil {
		t.Fatal(err)
	}
	old := statuslineGOOS
	t.Cleanup(func() { statuslineGOOS = old })

	statuslineGOOS = "linux"
	code, _, stderr := captureBoth(t, func() int { return run([]string{"statusline", "install"}) })
	if code != 1 || !strings.Contains(stderr, "#756") {
		t.Fatalf("install on linux = %d %q, want 1 naming #756", code, stderr)
	}
	if got, _ := os.ReadFile(settings); !bytes.Equal(got, before) {
		t.Fatalf("refused install wrote %s", got)
	}

	statuslineGOOS = "darwin"
	if code, out, errOut := captureBoth(t, func() int { return run([]string{"statusline", "install"}) }); code != 0 {
		t.Fatalf("install on darwin = %d %s %s", code, out, errOut)
	}
	statuslineGOOS = "linux" // uninstall is never refused, so a synced settings file can be restored anywhere
	if code, out, errOut := captureBoth(t, func() int { return run([]string{"statusline", "uninstall"}) }); code != 0 {
		t.Fatalf("uninstall on linux = %d %s %s", code, out, errOut)
	}
	if got, _ := os.ReadFile(settings); !bytes.Equal(got, before) {
		t.Fatalf("round trip through the CLI: %s", got)
	}
}

// The help states the accepted lost-update limit (owner ruling Q1).
//
// spec: harness / Claude Code status line wrapper
func TestStatuslineHelpStatesLimit(t *testing.T) {
	code, out, _ := captureBoth(t, func() int { return run([]string{"statusline", "--help"}) })
	if code != 0 || !strings.Contains(out, "after that check and before the replacement is overwritten") {
		t.Fatalf("help = %d %s", code, out)
	}
	if code, _, _ := captureBoth(t, func() int { return run([]string{"statusline", "bogus"}) }); code != 2 {
		t.Fatalf("unknown subcommand = %d, want 2", code)
	}
}

// buildStatuslineBinary builds ateam into a directory whose path has a space and an apostrophe.
func buildStatuslineBinary(t *testing.T) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	bin := filepath.Join(t.TempDir(), "it's a dir", "ateam")
	build := exec.CommandContext(ctx, "go", "build", "-race=false", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

// installedCommand installs the wrapper for userCmd with bin and returns the command Claude Code would run.
func installedCommand(t *testing.T, settings, bin, userCmd string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
		t.Fatal(err)
	}
	sl, _ := json.Marshal(map[string]any{"statusLine": map[string]any{"type": "command", "command": userCmd}})
	if err := os.WriteFile(settings, sl, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := usage.InstallStatusLine(settings, bin); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		StatusLine struct{ Command string } `json:"statusLine"`
	}
	data, _ := os.ReadFile(settings)
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return doc.StatusLine.Command
}

// hostRun starts command as task 2.0 observed Claude Code doing it: /bin/sh -c in a new process group.
func hostRun(command string, stdin []byte) *exec.Cmd {
	cmd := exec.Command("/bin/sh", "-c", command)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin = bytes.NewReader(stdin)
	return cmd
}

func outcome(t *testing.T, cmd *exec.Cmd) (stdout, stderr string, status string) {
	t.Helper()
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	_ = cmd.Run()
	return o.String(), e.String(), cmd.ProcessState.String()
}

// End to end through the shell, as Claude Code invokes it, from a binary path with a space and an apostrophe: the
// wrapped command's stdout, stderr and termination equal the user's command run directly.
//
// spec: harness / Claude Code status line wrapper
func TestStatuslineWrapperMatchesHostInvocation(t *testing.T) {
	if runtime.GOOS != "darwin" {
		// The comparison is against the invocation task 2.0 observed on macOS, whose /bin/sh hands a single command
		// the process; Linux's /bin/sh (dash) stays the parent and reports the signal itself. Linux is cut (#756).
		t.Skip("Claude Code's status line invocation is observed on macOS only (#756)")
	}
	bin := buildStatuslineBinary(t) // before statuslineHome: the build needs the real module cache
	settings := statuslineHome(t)
	payload := []byte(`{"session_id":"s","rate_limits":{"seven_day":{"used_percentage":45,"resets_at":4000000000}}}`)
	for _, userCmd := range []string{
		`printf '<%s>' "$(cat)"; echo oops >&2; exit 3`,
		`x=$(cat | wc -c); [ "$x" -gt 0 ] && echo "bytes:$x" | tr b B`,
		`echo partial; kill -9 $$`,
		`cat; kill -TERM $$`,
	} {
		t.Run(userCmd, func(t *testing.T) {
			wrapped := installedCommand(t, settings, bin, userCmd)
			if !strings.Contains(wrapped, `it'\''s a dir`) {
				t.Fatalf("executable not shell-escaped: %s", wrapped)
			}
			wo, we, ws := outcome(t, hostRun(userCmd, payload))
			o, e, s := outcome(t, hostRun(wrapped, payload))
			if o != wo || e != we || s != ws {
				t.Fatalf("wrapped = (%q, %q, %s), direct = (%q, %q, %s)", o, e, s, wo, we, ws)
			}
		})
	}
}

// Claude Code cancels with SIGTERM to the process group it created; through the wrapper that still reaches the
// user's command and a child it started.
//
// spec: harness / Claude Code status line wrapper
func TestStatuslineCancellationReachesGrandchild(t *testing.T) {
	bin := buildStatuslineBinary(t) // before statuslineHome: the build needs the real module cache
	settings := statuslineHome(t)
	pidFile := filepath.Join(t.TempDir(), "pid")
	wrapped := installedCommand(t, settings, bin, `sleep 30 & echo $! > '`+pidFile+`'; wait`)
	cmd := hostRun(wrapped, []byte(`{}`))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if b, err := os.ReadFile(pidFile); err == nil && len(bytes.TrimSpace(b)) > 0 {
			pid, _ = strconv.Atoi(string(bytes.TrimSpace(b)))
			break
		}
	}
	if pid == 0 {
		t.Fatal("the user's command never started its child")
	}
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if err := syscall.Kill(pid, 0); err != nil {
			return // the grandchild is gone
		}
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("grandchild %d survived the group SIGTERM", pid)
		}
	}
}
