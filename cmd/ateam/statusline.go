package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/c360studio/ateam/internal/usage"
)

// statuslineGOOS is the operating system install checks; a var so a test can exercise the refusal on macOS.
var statuslineGOOS = runtime.GOOS

const statuslineUsage = `Usage: ateam statusline <install | uninstall | run --state <state>>

Opt-in Claude Code status line wrapper (#743). Claude Code sends plan usage only to the status line command; the
wrapper saves that reading for ateam serve's /api/usage and runs your own status line command unchanged.

  install     Replace only the command of the statusLine setting in ~/.claude/settings.json with the wrapper, which
              carries your original command. Nothing else (init, doctor, upgrades) ever installs it. macOS only (#756).
  uninstall   Restore ~/.claude/settings.json byte for byte. Refuses, writing nothing, if the status line was changed
              since install; settings changed elsewhere in the file are kept.
  run         What Claude Code calls; not for direct use.

Limit: ateam re-reads the settings file just before replacing it and writes nothing if it changed, but a change Claude
Code itself writes after that check and before the replacement is overwritten. Avoid changing settings in an open
Claude Code session while installing or uninstalling.`

func runStatusline(args []string) int {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Println(statuslineUsage)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	if len(args) > 1 && isHelp(args[1]) {
		fmt.Println(statuslineUsage)
		return 0
	}
	switch args[0] {
	case "run":
		if len(args) != 3 || args[1] != "--state" {
			fmt.Fprintln(os.Stderr, "ateam statusline run: needs --state <state>")
			return 2
		}
		code, sig := usage.RunStatusLine(args[2], os.Stdin, os.Stdout, os.Stderr, time.Now)
		if sig != 0 {
			// Re-raise the signal that ended the user's command, so Claude Code sees the same termination.
			// The runtime delivers it asynchronously, so wait for it rather than racing it with a normal exit; the
			// exit code below remains only if the signal is ignored (inherited SIG_IGN).
			signal.Reset(sig)
			_ = syscall.Kill(os.Getpid(), sig)
			time.Sleep(time.Second)
		}
		return code
	case "install", "uninstall":
		if len(args) != 1 {
			fmt.Fprintf(os.Stderr, "ateam statusline %s: takes no arguments\n", args[0])
			return 2
		}
	default:
		fmt.Fprintf(os.Stderr, "ateam statusline: unknown subcommand %q\n%s\n", args[0], statuslineUsage)
		return 2
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ateam statusline: %v\n", err)
		return 1
	}
	settings := filepath.Join(home, ".claude", "settings.json")
	if args[0] == "uninstall" {
		if err := usage.UninstallStatusLine(settings); err != nil {
			fmt.Fprintf(os.Stderr, "ateam statusline uninstall: %v\n", err)
			return 1
		}
		fmt.Printf("Restored the status line in %s.\n", settings)
		return 0
	}
	if statuslineGOOS != "darwin" {
		fmt.Fprintf(os.Stderr, "ateam statusline install: %s is not supported; Claude Code's status line invocation was observed on macOS only (#756)\n", statuslineGOOS)
		return 1
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ateam statusline install: %v\n", err)
		return 1
	}
	changed, err := usage.InstallStatusLine(settings, exe)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ateam statusline install: %v\n", err)
		return 1
	}
	if !changed {
		fmt.Printf("The wrapper is already installed in %s.\n", settings)
		return 0
	}
	fmt.Printf("Installed the status line wrapper in %s; ateam statusline uninstall restores it.\n", settings)
	return 0
}
