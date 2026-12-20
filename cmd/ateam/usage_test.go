package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/usage"
)

func ptr[T any](v T) *T { return &v }

// Expected lines are written out by hand from the spec scenarios; a cell is 5 percentage points.
//
// spec: harness / Usage command
func TestFormatUsage(t *testing.T) {
	zone := time.FixedZone("UTC+2", 2*60*60)
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, zone)
	later := ptr(time.Date(2026, 12, 21, 12, 5, 0, 0, time.UTC)) // 14:05 in zone
	used := func(p float64) usage.Window {
		return usage.Window{Window: "primary", WindowMinutes: ptr(int64(10080)), UsedPercent: &p, ResetsAt: later}
	}
	const (
		none = "░░░░░░░░░░░░░░░░░░░░"
		full = "████████████████████"
	)
	for _, tc := range []struct {
		name string
		w    usage.Window
		want string // after the host column
	}{
		{"codex used", used(27), "weekly  █████░░░░░░░░░░░░░░░   27% used  resets Dec 21 14:05"},
		{"antigravity left", usage.Window{Group: "Gemini Models", Window: "weekly", RemainingFraction: ptr(0.41), ResetsAt: later},
			"Gemini Models weekly  ████████████░░░░░░░░   59% used  resets Dec 21 14:05"},
		{"a real zero", used(0), "weekly  " + none + "    0% used  resets Dec 21 14:05"},
		{"under half a cell", used(2.4), "weekly  " + none + "    2% used  resets Dec 21 14:05"},
		{"half a cell", used(2.5), "weekly  █░░░░░░░░░░░░░░░░░░░    3% used  resets Dec 21 14:05"},
		{"a tie as used", used(7.5), "weekly  ██░░░░░░░░░░░░░░░░░░    8% used  resets Dec 21 14:05"},
		{"the same tie as left", usage.Window{Window: "weekly", RemainingFraction: ptr(0.925), ResetsAt: later},
			"weekly  ██░░░░░░░░░░░░░░░░░░    8% used  resets Dec 21 14:05"},
		{"controls in the labels", usage.Window{Group: "Models\nOther é", Window: "a\r\x1b[31m"}, `Models\nOther é a\r\x1b[31m  unknown (usage not reported)`},
		{"at the limit", used(100), "weekly  " + full + "  100% used  resets Dec 21 14:05"},
		{"over the limit", used(120), "weekly  " + full + "  120% used  resets Dec 21 14:05"},
		{"nothing left", usage.Window{Window: "5h", RemainingFraction: ptr(0.0), ResetsAt: later}, "5-hour  " + full + "  100% used  resets Dec 21 14:05"},
		{"no reset", usage.Window{Window: "5h", RemainingFraction: ptr(1.0)}, "5-hour  " + none + "    0% used  reset unknown (time not reported)"},
		{"no figure", usage.Window{Window: "five_hour", ResetsAt: later}, "5-hour  unknown (usage not reported)"},
		{"resets one second from now", usage.Window{Window: "seven_day", UsedPercent: ptr(50.0), ResetsAt: ptr(now.Add(time.Second))},
			"weekly  ██████████░░░░░░░░░░   50% used  resets Dec 19 12:00"},
		{"resets now", usage.Window{Window: "seven_day", UsedPercent: ptr(50.0), ResetsAt: &now}, "weekly  unknown (reset passed at Dec 19 12:00)"},
		{"disabled", usage.Window{Group: "Claude and GPT models", Window: "5h", Disabled: true}, "Claude and GPT models 5-hour  disabled"},
		{"other name", usage.Window{Window: "spend_limit", ResetsAt: later}, "spend_limit  unknown (usage not reported)"},
		{"five hours in minutes", usage.Window{Window: "primary", WindowMinutes: ptr(int64(300))}, "5-hour  unknown (usage not reported)"},
		{"days", usage.Window{Window: "primary", WindowMinutes: ptr(int64(4320))}, "3-day  unknown (usage not reported)"},
		{"minutes", usage.Window{Window: "primary", WindowMinutes: ptr(int64(90))}, "90-minute  unknown (usage not reported)"},
	} {
		rep := usage.Report{Hosts: []usage.Host{{Host: "codex", Status: usage.StatusOK, Windows: []usage.Window{tc.w}}}}
		if got, want := formatUsage(rep, now), "Codex  "+tc.want+"\n"; got != want {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, want)
		}
	}

	rep := usage.Report{Hosts: []usage.Host{
		{Host: "claude", Status: usage.StatusUnknown, Reason: "no\nreading\r\x1byet"},
		{Host: "codex", Status: usage.StatusOK, Windows: []usage.Window{used(27)}},
		{Host: "antigravity", Status: usage.StatusOK, Windows: []usage.Window{{Group: "A\nB", Window: "5h"}}},
	}}
	want := `Claude Code  unknown: no\nreading\r\x1byet` + "\n" +
		"Codex        weekly       █████░░░░░░░░░░░░░░░   27% used  resets Dec 21 14:05\n" +
		`Antigravity  A\nB 5-hour  unknown (usage not reported)` + "\n"
	if got := formatUsage(rep, now); got != want {
		t.Errorf("columns:\n%s\nwant:\n%s", got, want)
	}

	// A host that is not installed has no line and does not widen the columns.
	rep.Hosts[0].NotInstalled, rep.Hosts[2].NotInstalled = true, true
	if got, want := formatUsage(rep, now), "Codex  weekly  █████░░░░░░░░░░░░░░░   27% used  resets Dec 21 14:05\n"; got != want {
		t.Errorf("one installed:\n got %q\nwant %q", got, want)
	}
}

// spec: harness / Usage command
func TestUsageCommand(t *testing.T) {
	bin, home := t.TempDir(), t.TempDir()
	ran := filepath.Join(home, "agy-ran")
	// A fake agy that records its run and prints one recorded-shape bucket with 41% left.
	script := "#!/bin/sh\n: > '" + ran + "'\n" + `echo '{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini Models","buckets":[{"window":"weekly","remaining_fraction":0.41,"reset_time":"2099-12-20T11:08:50Z"}]}]}}}'` + "\n"
	if err := os.WriteFile(filepath.Join(bin, "agy"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir()) // installed, so unknown keeps its line on a machine without claude
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))

	for _, args := range [][]string{{"usage", "--bogus"}, {"usage", "extra"}, {"usage", "--json", "extra"}} {
		code, stdout, stderr := captureBoth(t, func() int { return run(args) })
		if code != 2 || stdout != "" || !strings.Contains(stderr, "Usage: ateam usage") {
			t.Errorf("run(%q) = %d, stdout %q, stderr %q; want 2 with usage on stderr", args, code, stdout, stderr)
		}
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Fatalf("a refused argument ran agy (stat err %v)", err)
	}

	// Claude Code and Codex have no source here: unknown is a result, not a failure.
	code, stdout, stderr := captureBoth(t, func() int { return run([]string{"usage"}) })
	if code != 0 || stderr != "" || !strings.Contains(stdout, "Antigravity  Gemini Models weekly  ████████████░░░░░░░░   59% used  resets ") ||
		!strings.Contains(stdout, "Claude Code  unknown: no reading yet") || !strings.Contains(stdout, "Codex        unknown: ") {
		t.Errorf("usage = %d, stderr %q:\n%s", code, stderr, stdout)
	}

	code, stdout, stderr = captureBoth(t, func() int { return run([]string{"usage", "--json"}) })
	var rep usage.Report
	if err := json.Unmarshal([]byte(stdout), &rep); err != nil || code != 0 || stderr != "" {
		t.Fatalf("usage --json = %d, %v, stderr %q:\n%s", code, err, stderr, stdout)
	}
	if h := rep.Hosts[2]; h.Host != "antigravity" || h.ReadAt == nil || len(h.Windows) != 1 ||
		h.Windows[0].RemainingFraction == nil || *h.Windows[0].RemainingFraction != 0.41 || h.Windows[0].UsedPercent != nil {
		t.Errorf("--json antigravity = %+v, want the host's own remaining fraction", h)
	}
}

// spec: harness / Usage command
func TestUsageNoServiceInstalled(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("CODEX_HOME", "")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	code, stdout, stderr := captureBoth(t, func() int { return run([]string{"usage"}) })
	if want := "no service found: Claude Code, Codex and Antigravity are not installed\n"; code != 0 || stdout != want || stderr != "" {
		t.Errorf("usage = %d, stdout %q, stderr %q; want 0 and %q", code, stdout, stderr, want)
	}
	code, stdout, _ = captureBoth(t, func() int { return run([]string{"usage", "--json"}) })
	var rep struct{ Hosts []map[string]any }
	if err := json.Unmarshal([]byte(stdout), &rep); err != nil || code != 0 || len(rep.Hosts) != 3 {
		t.Fatalf("usage --json = %d, %v:\n%s", code, err, stdout)
	}
	// The members an unknown host had before #808, and no other.
	for i, name := range []string{"claude", "codex", "antigravity"} {
		h := rep.Hosts[i]
		if h["host"] != name || h["status"] != "unknown" || h["reason"] == "" || h["source"] == nil || h["stability"] == nil || len(h) != 5 {
			t.Errorf("--json host %d = %v, want %s unknown with a reason and no new member", i, h, name)
		}
	}
}
