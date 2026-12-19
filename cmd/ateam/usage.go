package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/c360studio/ateam/internal/state"
	"github.com/c360studio/ateam/internal/usage"
)

const usageUsage = `Usage: ateam usage [--json]

Print subscription usage for Claude Code, Codex and Antigravity, one line per limit: a bar, the percent used and the
local reset time. A value the service does not give reads unknown, with the reason. A service that is not installed (no
command on PATH, no folder of its own, no reading) is left out.

  --json   Print the report itself: all three services, each with its own figures (Antigravity's are the share left)
           and reading time

Claude Code reads unknown until ateam statusline install has logged a reading (macOS).`

// runUsage prints the usage report. An unknown host is a result, so it exits 0; an undefined argument exits 2 before
// any source is read (#806).
func runUsage(args []string) int {
	fs := flag.NewFlagSet("usage", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the report as JSON")
	fs.Usage = func() { fmt.Fprintln(fs.Output(), usageUsage) }
	if err := parseFlags(fs, args); err != nil {
		return parseExit(err, 2)
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "ateam usage: unexpected argument %q\n", fs.Arg(0))
		fs.Usage()
		return 2
	}
	rep := usage.NewReader().Read(context.Background())
	if *asJSON {
		printJSON(rep)
		return 0
	}
	fmt.Print(formatUsage(rep, time.Now()))
	return 0
}

var usageHostNames = map[string]string{"claude": "Claude Code", "codex": "Codex", "antigravity": "Antigravity"}

// formatUsage renders one line per window of each installed host, with reset times in now's location.
func formatUsage(rep usage.Report, now time.Time) string {
	var rows [][3]string // host, window, reading
	var hostWidth, windowWidth int
	for _, h := range rep.Hosts {
		if h.NotInstalled {
			continue
		}
		name := h.Host
		if n, ok := usageHostNames[name]; ok {
			name = n
		}
		hostWidth = max(hostWidth, utf8.RuneCountInString(name))
		if h.Status != usage.StatusOK {
			rows = append(rows, [3]string{name, "", "unknown: " + state.Printable(h.Reason)})
			continue
		}
		for _, w := range h.Windows {
			label := windowLabel(w)
			windowWidth = max(windowWidth, utf8.RuneCountInString(label))
			rows = append(rows, [3]string{name, label, windowReading(w, now)})
		}
	}
	if len(rows) == 0 {
		return "no service found: Claude Code, Codex and Antigravity are not installed\n"
	}
	var b strings.Builder
	for _, r := range rows {
		if r[1] == "" {
			fmt.Fprintf(&b, "%-*s  %s\n", hostWidth, r[0], r[2])
			continue
		}
		fmt.Fprintf(&b, "%-*s  %-*s  %s\n", hostWidth, r[0], windowWidth, r[1], r[2])
	}
	return b.String()
}

// windowLabel gives the hosts' different names for the same limits one name (design D3).
func windowLabel(w usage.Window) string {
	label := w.Window
	if w.WindowMinutes != nil {
		switch m := *w.WindowMinutes; {
		case m == 10080:
			label = "weekly"
		case m%1440 == 0:
			label = fmt.Sprintf("%d-day", m/1440)
		case m%60 == 0:
			label = fmt.Sprintf("%d-hour", m/60)
		default:
			label = fmt.Sprintf("%d-minute", m)
		}
	}
	switch label {
	case "five_hour", "5h":
		label = "5-hour"
	case "seven_day":
		label = "weekly"
	}
	return state.Printable(strings.TrimSpace(w.Group + " " + label))
}

// windowReading is a window's bar, percent used and reset time, or unknown with the reason (design D9). Every host
// reads as used, so a fuller bar always means closer to the limit (design D2).
func windowReading(w usage.Window, now time.Time) string {
	var used float64
	switch {
	case w.Disabled:
		return "disabled"
	case w.UsedPercent != nil:
		used = *w.UsedPercent
	case w.RemainingFraction != nil:
		// Nine decimals drop the float noise of the subtraction, so a tie such as 7.5% rounds as a host's own used
		// percent does.
		used = math.Round((1-*w.RemainingFraction)*1e9) / 1e7
	default:
		return "unknown (usage not reported)"
	}
	reset := "reset unknown (time not reported)"
	if w.ResetsAt != nil {
		at := w.ResetsAt.In(now.Location()).Format("Jan 2 15:04")
		if !now.Before(*w.ResetsAt) {
			return "unknown (reset passed at " + at + ")"
		}
		reset = "resets " + at
	}
	return fmt.Sprintf("%s  %3.0f%% used  %s", state.Bar(used/100), math.Round(used), reset)
}
