package usage

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// usageLine is a token_count event line at ts with the given rate_limits JSON.
func usageLine(ts, limits string) string {
	return `{"timestamp":"` + ts + `","type":"event_msg","payload":{"type":"token_count","info":null,"rate_limits":` + limits + `}}`
}

// limits is a rate_limits object whose primary window reports used percent p.
func limits(p string) string {
	return `{"primary":{"used_percent":` + p + `,"window_minutes":10080,"resets_at":1796903221},"secondary":null,"plan_type":"pro"}`
}

// otherLine is a non-usage line, as Codex appends for messages and tool calls.
func otherLine(ts string) string {
	return `{"timestamp":"` + ts + `","type":"response_item","payload":{"type":"message","content":"hello"}}`
}

// writeLog writes lines (each newline-terminated) to sessions/rel and returns rel.
func writeLog(t *testing.T, sessions, rel string, lines ...string) string {
	t.Helper()
	path := filepath.Join(sessions, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	body := ""
	for _, l := range lines {
		body += l + "\n"
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return rel
}

func usedPercent(t *testing.T, h Host) float64 {
	t.Helper()
	if h.Status != StatusOK || len(h.Windows) == 0 || h.Windows[0].UsedPercent == nil {
		t.Fatalf("want an ok Codex reading, got %+v", h)
	}
	return *h.Windows[0].UsedPercent
}

// spec: harness / Subscription usage readings
func TestCodexRecordedEvent(t *testing.T) {
	line, err := os.ReadFile("testdata/codex-token-count.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	sessions := t.TempDir()
	rel := writeLog(t, sessions, "2026/12/08/rollout-x.jsonl", otherLine("2026-12-08T22:00:00Z"), strings.TrimSpace(string(line)))
	h := selectCodex(sessions, []string{rel})
	// Expected values copied by hand from testdata/codex-token-count.jsonl (Codex 0.174.0, recorded 2026-12-08).
	if h.Host != "codex" || h.Stability != "observed format" || h.PlanType != "pro" {
		t.Fatalf("labels = %+v", h)
	}
	if h.ReadAt == nil || !h.ReadAt.Equal(time.Date(2026, 12, 8, 22, 1, 35, 909e6, time.UTC)) {
		t.Fatalf("read_at = %v, want the event's own timestamp 2026-12-08T22:01:35.909Z", h.ReadAt)
	}
	if len(h.Windows) != 1 {
		t.Fatalf("secondary null must add no window: %+v", h.Windows)
	}
	w := h.Windows[0]
	if w.Window != "primary" || *w.UsedPercent != 100 || *w.WindowMinutes != 10080 || w.RemainingFraction != nil {
		t.Fatalf("window = %+v", w)
	}
	if w.ResetsAt == nil || !w.ResetsAt.Equal(time.Unix(1796903221, 0)) {
		t.Fatalf("resets_at = %v, want unix 1796903221", w.ResetsAt)
	}
}

// spec: harness / Subscription usage readings
func TestCodexSelectsLatestEventAcrossFiles(t *testing.T) {
	sessions := t.TempDir()
	// The judge's counterexample: A holds a 10:00 reading and is appended to (another event) at 10:10, so A is the
	// newer file; B holds a 10:05 reading. The latest reading is B's, whatever the files' mtimes or walk order.
	a := writeLog(t, sessions, "2026/12/08/rollout-a.jsonl", usageLine("2026-12-08T10:00:00Z", limits("10")), otherLine("2026-12-08T10:10:00Z"))
	b := writeLog(t, sessions, "2026/12/07/rollout-b.jsonl", usageLine("2026-12-08T10:05:00Z", limits("50")))
	older := time.Date(2026, 12, 8, 10, 5, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(sessions, filepath.FromSlash(b)), older, older); err != nil {
		t.Fatal(err)
	}
	for _, order := range [][]string{{a, b}, {b, a}} {
		h := selectCodex(sessions, order)
		if got := usedPercent(t, h); got != 50 {
			t.Fatalf("order %v: used_percent %v, want B's 50", order, got)
		}
		if !h.ReadAt.Equal(time.Date(2026, 12, 8, 10, 5, 0, 0, time.UTC)) {
			t.Fatalf("order %v: read_at %v, want 10:05", order, h.ReadAt)
		}
	}
	rels, err := listRollouts(sessions)
	if err != nil || !slices.Equal(rels, []string{b, a}) {
		t.Fatalf("listRollouts = %v, %v; want both files", rels, err)
	}
}

// spec: harness / Subscription usage readings
func TestCodexTieRule(t *testing.T) {
	sessions := t.TempDir()
	const ts = "2026-12-08T10:00:00Z"
	x := writeLog(t, sessions, "2026/12/08/rollout-x.jsonl", usageLine(ts, limits("1")))
	y := writeLog(t, sessions, "2026/12/08/rollout-y.jsonl", usageLine(ts, limits("2")))
	// Equal timestamps across files: the greater relative path (y) wins in either order.
	for _, order := range [][]string{{x, y}, {y, x}} {
		if got := usedPercent(t, selectCodex(sessions, order)); got != 2 {
			t.Fatalf("order %v: used_percent %v, want y's 2", order, got)
		}
	}
	// Equal timestamps within one file: the later line wins. An earlier timestamp written later does not.
	z := writeLog(t, sessions, "2026/12/08/rollout-z.jsonl",
		usageLine(ts, limits("3")), usageLine(ts, limits("4")), usageLine("2026-12-08T09:59:59Z", limits("5")))
	if got := usedPercent(t, selectCodex(sessions, []string{z})); got != 4 {
		t.Fatalf("within one file: used_percent %v, want the later equal-time line's 4", got)
	}
	// Fractional seconds order before the next whole second.
	w := writeLog(t, sessions, "2026/12/08/rollout-w.jsonl", usageLine("2026-12-08T10:00:00.5Z", limits("6")))
	if got := usedPercent(t, selectCodex(sessions, []string{w, z, y})); got != 6 {
		t.Fatalf("10:00:00.5 must beat 10:00:00: used_percent %v", got)
	}
}

// spec: harness / Subscription usage readings
func TestCodexEventsThatAreNotReadings(t *testing.T) {
	sessions := t.TempDir()
	long := `{"timestamp":"2026-12-08T10:00:00Z","type":"response_item","payload":{"output":"` + strings.Repeat("x", 100<<10) + `"}}`
	rel := writeLog(t, sessions, "rollout-n.jsonl",
		long,
		usageLine("2026-12-08T10:01:00Z", limits("20")),
		usageLine("2026-12-08T10:02:00Z", "null"), // a newer event without rate_limits is not a reading
		`{"timestamp":"2026-12-08T10:03:00Z","type":"response_item","payload":{"type":"message","content":"the token_count event"}}`,
		`{"timestamp":"2026-12-08T10:04:00Z","type":"event_msg","payload":{"type":"token_count","info":{}}}`, // rate_limits absent
	)
	// Codex is mid-append: a final line with no newline yet is not judged, even though it is cut short.
	f, err := os.OpenFile(filepath.Join(sessions, rel), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"timestamp":"2026-12-08T10:05:00Z","type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"used_pe`); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	h := selectCodex(sessions, []string{rel})
	if got := usedPercent(t, h); got != 20 {
		t.Fatalf("used_percent %v, want 20 from the only reading after a 100 KiB line", got)
	}
}

// spec: harness / Subscription usage readings
func TestCodexValidation(t *testing.T) {
	cases := []struct {
		name, limits string
		want         float64 // used_percent of the primary window when ok
		reason       string  // non-empty: unknown with this text
	}{
		{"above 100 kept", limits("120"), 120, ""},
		{"zero kept", limits("0"), 0, ""},
		{"negative", limits("-1"), 0, "used_percent missing, negative or not finite"},
		{"string", limits(`"50"`), 0, "unparseable latest Codex usage event"},
		{"missing", `{"primary":{"window_minutes":300,"resets_at":1},"plan_type":"pro"}`, 0, "used_percent missing"},
		{"no window", `{"primary":null,"secondary":null}`, 0, "no usage windows"},
		{"window_minutes missing", `{"primary":{"used_percent":5,"resets_at":1}}`, 0, "window_minutes missing"},
		{"resets_at missing", `{"primary":{"used_percent":5,"window_minutes":300}}`, 0, "resets_at missing"},
		{"bad secondary", `{"primary":{"used_percent":5,"window_minutes":300,"resets_at":1},"secondary":{"used_percent":-3,"window_minutes":10080,"resets_at":1}}`, 0, "secondary used_percent"},
		{"not an object", `[1,2]`, 0, "unparseable latest Codex usage event"},
		// 253402300800 is 10000-01-01T00:00:00Z: time.Unix accepts it, but it cannot be written as JSON (review R1).
		{"primary reset year 10000", `{"primary":{"used_percent":5,"window_minutes":300,"resets_at":253402300800}}`, 0, "primary resets_at cannot be reported"},
		{"secondary reset year 10000", `{"primary":{"used_percent":5,"window_minutes":300,"resets_at":1},"secondary":{"used_percent":6,"window_minutes":10080,"resets_at":253402300800}}`, 0, "secondary resets_at cannot be reported"},
		{"reset last second of 9999", `{"primary":{"used_percent":5,"window_minutes":300,"resets_at":253402300799}}`, 5, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sessions := t.TempDir()
			rel := writeLog(t, sessions, "rollout-v.jsonl", usageLine("2026-12-08T10:00:00Z", tc.limits))
			h := selectCodex(sessions, []string{rel})
			if tc.reason == "" {
				if got := usedPercent(t, h); got != tc.want {
					t.Fatalf("used_percent %v, want %v", got, tc.want)
				}
				return
			}
			if h.Status != StatusUnknown || !strings.Contains(h.Reason, tc.reason) || h.ReadAt != nil || h.Windows != nil {
				t.Fatalf("want unknown with %q and no figure, got %+v", tc.reason, h)
			}
		})
	}
	// Both windows, with resets_at 0 omitted rather than shown as 1970.
	sessions := t.TempDir()
	rel := writeLog(t, sessions, "rollout-v.jsonl", usageLine("2026-12-08T10:00:00Z",
		`{"primary":{"used_percent":12.5,"window_minutes":300,"resets_at":0},"secondary":{"used_percent":40,"window_minutes":10080,"resets_at":1796903221}}`))
	h := selectCodex(sessions, []string{rel})
	if h.Status != StatusOK || len(h.Windows) != 2 || h.PlanType != "" {
		t.Fatalf("want two windows and no plan, got %+v", h)
	}
	if p := h.Windows[0]; p.Window != "primary" || *p.UsedPercent != 12.5 || *p.WindowMinutes != 300 || p.ResetsAt != nil {
		t.Fatalf("primary = %+v", p)
	}
	if s := h.Windows[1]; s.Window != "secondary" || *s.UsedPercent != 40 || *s.WindowMinutes != 10080 || s.ResetsAt == nil {
		t.Fatalf("secondary = %+v", s)
	}
}

// spec: harness / Subscription usage readings
func TestCodexUnknownNeverFallsBack(t *testing.T) {
	sessions := t.TempDir()
	good := writeLog(t, sessions, "2026/12/07/rollout-old.jsonl", usageLine("2026-12-07T10:00:00Z", limits("30")))

	// A malformed latest reading is unknown, not the older valid one.
	bad := writeLog(t, sessions, "2026/12/08/rollout-new.jsonl", usageLine("2026-12-08T10:00:00Z", limits("-5")))
	if h := selectCodex(sessions, []string{good, bad}); h.Status != StatusUnknown || !strings.Contains(h.Reason, "rollout-new.jsonl line 1") {
		t.Fatalf("malformed latest: want unknown naming it, got %+v", h)
	}
	// A usage event whose time cannot be read could be the latest: unknown.
	noTime := writeLog(t, sessions, "2026/12/08/rollout-t.jsonl", usageLine("yesterday", limits("40")))
	if h := selectCodex(sessions, []string{good, noTime}); h.Status != StatusUnknown || !strings.Contains(h.Reason, "without a readable timestamp") {
		t.Fatalf("unreadable timestamp: want unknown, got %+v", h)
	}
	// A usage time Go parses but cannot write as JSON (+24:00 zone) is unknown, not the older reading (review R1);
	// +23:59, the largest zone that can be written, is a valid reading.
	badZone := writeLog(t, sessions, "2026/12/08/rollout-z.jsonl", usageLine("2026-12-08T22:01:35+24:00", limits("40")))
	if h := selectCodex(sessions, []string{good, badZone}); h.Status != StatusUnknown || !strings.Contains(h.Reason, "timestamp cannot be reported") {
		t.Fatalf("+24:00 timestamp: want unknown, got %+v", h)
	}
	edgeZone := writeLog(t, sessions, "2026/12/08/rollout-e.jsonl", usageLine("2026-12-08T22:01:35+23:59", limits("41")))
	if got := usedPercent(t, selectCodex(sessions, []string{good, edgeZone})); got != 41 {
		t.Fatalf("+23:59 timestamp: used_percent %v, want 41", got)
	}
	// A complete line naming token_count that is not JSON: unknown.
	broken := writeLog(t, sessions, "2026/12/08/rollout-b.jsonl", `{"payload":{"type":"token_count"`)
	if h := selectCodex(sessions, []string{good, broken}); h.Status != StatusUnknown || !strings.Contains(h.Reason, "unparseable Codex log line") {
		t.Fatalf("broken line: want unknown, got %+v", h)
	}
	// A listed file that cannot be read could hold the latest reading: unknown.
	if h := selectCodex(sessions, []string{good, "2026/12/08/rollout-gone.jsonl"}); h.Status != StatusUnknown || !strings.Contains(h.Reason, "cannot read Codex log") {
		t.Fatalf("unreadable file: want unknown, got %+v", h)
	}
	if os.Getuid() != 0 { // root reads both
		if err := os.Chmod(filepath.Join(sessions, filepath.FromSlash(bad)), 0); err != nil {
			t.Fatal(err)
		}
		if h := selectCodex(sessions, []string{good, bad}); h.Status != StatusUnknown || !strings.Contains(h.Reason, "cannot read Codex log") {
			t.Fatalf("file without read permission: want unknown, got %+v", h)
		}
		closed := filepath.Join(sessions, "2026", "12", "08")
		if err := os.Chmod(closed, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(closed, 0o755) })
		if _, err := listRollouts(sessions); err == nil || !strings.Contains(err.Error(), "cannot read Codex session logs") {
			t.Fatalf("folder without read permission: err = %v, want it named", err)
		}
	}
	// Control: the older reading alone is ok.
	if got := usedPercent(t, selectCodex(sessions, []string{good})); got != 30 {
		t.Fatalf("control used_percent %v", got)
	}
}

// spec: harness / Subscription usage readings
func TestReadCodexUsesCodexHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	if h := readCodex(); h.Status != StatusUnknown || h.Reason != "no Codex session logs" {
		t.Fatalf("no sessions dir: %+v", h)
	}
	sessions := filepath.Join(home, "sessions")
	writeLog(t, sessions, "2026/12/08/notes.jsonl", usageLine("2026-12-08T11:00:00Z", limits("99")))
	if h := readCodex(); h.Status != StatusUnknown || h.Reason != "no Codex usage events" {
		t.Fatalf("no rollout files: %+v", h)
	}
	writeLog(t, sessions, "2026/12/08/rollout-1.jsonl", usageLine("2026-12-08T10:00:00Z", limits("7")))
	if got := usedPercent(t, readCodex()); got != 7 {
		t.Fatalf("used_percent %v, want 7 from $CODEX_HOME/sessions (notes.jsonl is not a rollout)", got)
	}
}
