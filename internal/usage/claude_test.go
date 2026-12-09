package usage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

func payload(t *testing.T, session string, windows map[string][2]float64) []byte {
	t.Helper()
	rl := map[string]any{}
	for name, w := range windows {
		rl[name] = map[string]any{"used_percentage": w[0], "resets_at": int64(w[1])}
	}
	b, err := json.Marshal(map[string]any{"session_id": session, "cwd": "/w/" + session, "rate_limits": rl,
		"context_window": map[string]any{"total_input_tokens": 10, "current_usage": nil}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// line builds a log line by hand, in the D4 form, independently of logLine.
func line(seen time.Time, rateLimits string) string {
	return fmt.Sprintf(`{"rate_limits":%s,"seen_at":%q}`, rateLimits, seen.UTC().Format(time.RFC3339Nano))
}

func writeClaudeLog(t *testing.T, day time.Time, lines ...string) {
	t.Helper()
	if err := os.MkdirAll(cacheDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(logPath(cacheDir(), day), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, l := range lines {
		if _, err := f.WriteString(l + "\n"); err != nil {
			t.Fatal(err)
		}
	}
}

func logLines(t *testing.T, day time.Time) []string {
	t.Helper()
	data, err := os.ReadFile(logPath(cacheDir(), day))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// History table, expected values written from the D4 rule: per window the later resets_at wins, then the higher
// share; an equal figure keeps its first-seen time; a lower or older figure from an idle session changes nothing.
//
// spec: harness / Claude Code status line wrapper
func TestJoinKeepsNewestFigure(t *testing.T) {
	steps := []struct {
		at   time.Duration
		used float64
		r    int64
		want cachedWindow
	}{
		{0, 10, 1000, cachedWindow{10, 1000, t0}},
		{time.Minute, 30, 1000, cachedWindow{30, 1000, t0.Add(time.Minute)}},           // higher share, same window
		{2 * time.Minute, 20, 1000, cachedWindow{30, 1000, t0.Add(time.Minute)}},       // idle session's older figure
		{3 * time.Minute, 30, 1000, cachedWindow{30, 1000, t0.Add(time.Minute)}},       // repeat keeps first-seen time
		{4 * time.Minute, 5, 2000, cachedWindow{5, 2000, t0.Add(4 * time.Minute)}},     // a new window resets the share
		{5 * time.Minute, 90, 1000, cachedWindow{5, 2000, t0.Add(4 * time.Minute)}},    // the old window never returns
		{6 * time.Minute, 120, 2000, cachedWindow{120, 2000, t0.Add(6 * time.Minute)}}, // above 100 kept as given
		{5 * time.Minute, 120, 2000, cachedWindow{120, 2000, t0.Add(5 * time.Minute)}}, // an earlier sighting, read late
	}
	kept := map[string]cachedWindow{}
	for i, s := range steps {
		join(kept, "five_hour", cachedWindow{s.used, s.r, t0.Add(s.at)})
		got := kept["five_hour"]
		if got.UsedPercentage != s.want.UsedPercentage || got.ResetsAt != s.want.ResetsAt || !got.SeenAt.Equal(s.want.SeenAt) {
			t.Fatalf("step %d: kept %+v, want %+v", i, got, s.want)
		}
	}
}

// Lines in every order, split across two daily files, join to the same reading; the reference is written by hand from
// the D4 rule, not computed by join.
//
// spec: harness / Claude Code status line wrapper
func TestReadLogIsOrderIndependent(t *testing.T) {
	now := t0
	lines := []string{
		line(t0.Add(-3*time.Hour), `{"five_hour":{"used_percentage":10,"resets_at":4000000000}}`),
		line(t0.Add(-2*time.Hour), `{"five_hour":{"used_percentage":30,"resets_at":4000000000},"seven_day":{"used_percentage":5,"resets_at":4100000000}}`),
		line(t0.Add(-1*time.Hour), `{"five_hour":{"used_percentage":20,"resets_at":4000000000}}`),                                                             // idle repeat of an older figure
		line(t0.Add(-90*time.Minute), `{"five_hour":{"used_percentage":30,"resets_at":4000000000}}`),                                                          // equal figure, later
		line(t0.Add(-26*time.Hour), `{"seven_day":{"used_percentage":40,"resets_at":4000000000},"spend_limit":{"used_percentage":1,"resets_at":4200000000}}`), // older window
		line(t0.Add(-25*time.Hour), `{"seven_day":{"used_percentage":2,"resets_at":4100000000}}`),
		line(t0.Add(-30*time.Minute), `null`),
	}
	want := map[string]cachedWindow{
		"five_hour":   {30, 4000000000, t0.Add(-2 * time.Hour)},
		"seven_day":   {5, 4100000000, t0.Add(-2 * time.Hour)},
		"spend_limit": {1, 4200000000, t0.Add(-26 * time.Hour)},
	}
	rng := rand.New(rand.NewSource(1))
	for trial := 0; trial < 50; trial++ {
		t.Run(strconv.Itoa(trial), func(t *testing.T) {
			isolateHome(t)
			for _, i := range rng.Perm(len(lines)) {
				day := now
				if rng.Intn(2) == 0 {
					day = now.AddDate(0, 0, -1)
				}
				writeClaudeLog(t, day, lines[i])
			}
			kept, n, err := readLog(now)
			if err != nil || n != len(lines) {
				t.Fatalf("readLog = %d lines, %v", n, err)
			}
			for name, w := range want {
				g := kept[name]
				if g.UsedPercentage != w.UsedPercentage || g.ResetsAt != w.ResetsAt || !g.SeenAt.Equal(w.SeenAt) {
					t.Fatalf("%s = %+v, want %+v", name, g, w)
				}
			}
		})
	}
}

// TestAppendHelperProcess is not a test: run by TestConcurrentAppendsFromSeparateProcesses as a separate writer.
//
// spec: harness / Claude Code status line wrapper
func TestAppendHelperProcess(t *testing.T) {
	id := os.Getenv("ATEAM_TEST_APPEND_WRITER")
	if id == "" {
		t.Skip("helper process")
	}
	for i := 0; i < 200; i++ {
		var p map[string]json.RawMessage
		_ = json.Unmarshal(payload(t, id, map[string][2]float64{"five_hour": {float64(i), 4e9}}), &p)
		l, _ := logLine(p, t0.Add(time.Duration(i)*time.Second))
		if err := appendLine(l, cacheDir(), t0); err != nil {
			t.Fatal(err)
		}
	}
}

// Four processes append 200 lines each at once, with no lock: every line is read back whole, each session is present,
// and the join holds the greatest figure any of them wrote (199, first seen at t0+199s).
//
// spec: harness / Claude Code status line wrapper
func TestConcurrentAppendsFromSeparateProcesses(t *testing.T) {
	home := isolateHome(t)
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAppendHelperProcess$")
			cmd.Env = append(os.Environ(), "HOME="+home, "XDG_CACHE_HOME="+filepath.Join(home, ".cache"), "ATEAM_TEST_APPEND_WRITER=s"+strconv.Itoa(w))
			out, err := cmd.CombinedOutput()
			if err != nil {
				errs[w] = fmt.Errorf("%v: %s", err, out)
			}
		}(w)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	kept, n, err := readLog(t0)
	if err != nil || n != 800 {
		t.Fatalf("readLog = %d valid lines, %v; want 800", n, err)
	}
	if w := kept["five_hour"]; w.UsedPercentage != 199 || !w.SeenAt.Equal(t0.Add(199*time.Second)) {
		t.Fatalf("five_hour = %+v", w)
	}
	all := strings.Join(logLines(t, t0), "\n")
	for w := 0; w < 4; w++ {
		if !strings.Contains(all, `"session_id":"s`+strconv.Itoa(w)+`"`) {
			t.Fatalf("session s%d lost", w)
		}
	}
}

// Each line keeps seen_at and the payload's session_id, cwd, rate_limits and context_window as given: nulls kept,
// absent members left out, other members dropped, one line with no newline inside. A non-object payload is not logged.
//
// spec: harness / Claude Code status line wrapper
func TestLogLineKeepsSnapshotAsGiven(t *testing.T) {
	var p map[string]json.RawMessage
	in := `{"session_id":"s","cwd":"/w",
	  "context_window":{"total_input_tokens":5,"current_usage":null},"transcript_path":"/secret","model":{"id":"x"}}`
	if err := json.Unmarshal([]byte(in), &p); err != nil {
		t.Fatal(err)
	}
	l, ok := logLine(p, t0)
	want := `{"context_window":{"total_input_tokens":5,"current_usage":null},"cwd":"/w","seen_at":"2026-12-09T10:00:00Z","session_id":"s"}` + "\n"
	if !ok || string(l) != want {
		t.Fatalf("line = %q, want %q", l, want)
	}
	for _, bad := range []string{`null`, `[1]`, `3`} {
		var q map[string]json.RawMessage
		_ = json.Unmarshal([]byte(bad), &q)
		if _, ok := logLine(q, t0); ok {
			t.Fatalf("%s logged", bad)
		}
	}
}

// Invalid lines are skipped whole and never read as 0 (review R2 on PR #753, now per line): alone they leave claude
// unknown with no figure; beside a valid line they do not replace its figure.
//
// spec: harness / Subscription usage readings
func TestReadClaudeSkipsInvalidLines(t *testing.T) {
	now := time.Unix(5000, 0)
	seen := `"seen_at":"2026-12-09T10:00:00Z"`
	bad := map[string]string{
		"torn":               `{"rate_limits":{"five_hour":{"used_percentage":90,"resets_at":6000}},"seen_at":"2026-12-09T1`,
		"not an object":      `[1,2]`,
		"null":               `null`,
		"missing seen_at":    `{"rate_limits":{"five_hour":{"used_percentage":90,"resets_at":6000}}}`,
		"zero seen_at":       `{"rate_limits":{"five_hour":{"used_percentage":90,"resets_at":6000}},"seen_at":"0001-01-01T00:00:00Z"}`,
		"missing figure":     `{"rate_limits":{"five_hour":{"resets_at":6000}},` + seen + `}`,
		"null figure":        `{"rate_limits":{"five_hour":{"used_percentage":null,"resets_at":6000}},` + seen + `}`,
		"negative figure":    `{"rate_limits":{"five_hour":{"used_percentage":-5,"resets_at":6000}},` + seen + `}`,
		"string figure":      `{"rate_limits":{"five_hour":{"used_percentage":"95","resets_at":6000}},` + seen + `}`,
		"unencodable reset":  `{"rate_limits":{"five_hour":{"used_percentage":95,"resets_at":999999999999}},` + seen + `}`,
		"fractional reset":   `{"rate_limits":{"five_hour":{"used_percentage":95,"resets_at":6000.5}},` + seen + `}`,
		"zero reset":         `{"rate_limits":{"five_hour":{"used_percentage":95,"resets_at":0}},` + seen + `}`,
		"missing reset":      `{"rate_limits":{"five_hour":{"used_percentage":95}},` + seen + `}`,
		"window not object":  `{"rate_limits":{"five_hour":3},` + seen + `}`,
		"rate_limits string": `{"rate_limits":"x",` + seen + `}`,
		"one bad of two":     `{"rate_limits":{"seven_day":{"used_percentage":99,"resets_at":7000},"five_hour":{"used_percentage":-1,"resets_at":6000}},` + seen + `}`,
	}
	for name, l := range bad {
		t.Run(name, func(t *testing.T) {
			isolateHome(t)
			writeClaudeLog(t, now, l)
			h := readClaude(now)
			if h.Status != StatusUnknown || h.Windows != nil || h.ReadAt != nil || !strings.Contains(h.Reason, "no reading yet") {
				t.Fatalf("%+v, want unknown with no figure", h)
			}
			if _, err := json.Marshal(Report{Hosts: []Host{h}}); err != nil {
				t.Fatalf("report does not encode: %v", err)
			}
			writeClaudeLog(t, now, line(time.Unix(4000, 0), `{"five_hour":{"used_percentage":0,"resets_at":6000},"seven_day":{"used_percentage":120,"resets_at":7000}}`))
			h = readClaude(now)
			if h.Status != StatusOK || len(h.Windows) != 2 || *h.Windows[0].UsedPercent != 0 || *h.Windows[1].UsedPercent != 120 {
				t.Fatalf("valid line beside it: %+v", h)
			}
		})
	}
}

// The reader keeps today's file and the seven before it, deletes older log files, and leaves other files alone.
//
// spec: harness / Claude Code status line wrapper
func TestReadLogPrunesFilesOlderThanEightDays(t *testing.T) {
	isolateHome(t)
	l := line(t0, `{"five_hour":{"used_percentage":1,"resets_at":4000000000}}`)
	for d := 0; d <= 9; d++ {
		writeClaudeLog(t, t0.AddDate(0, 0, -d), l)
	}
	writeClaudeLog(t, t0.AddDate(0, 0, 1), l) // a later date (clock skew) is read, not deleted
	other := filepath.Join(cacheDir(), "claude-statusline-notes.jsonl")
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, n, err := readLog(t0)
	if err != nil || n != 9 {
		t.Fatalf("readLog = %d lines, %v; want 9 (8 days and tomorrow)", n, err)
	}
	for d := -1; d <= 9; d++ {
		_, err := os.Stat(logPath(cacheDir(), t0.AddDate(0, 0, -d)))
		if kept := err == nil; kept != (d <= 7) {
			t.Fatalf("day -%d kept = %v", d, kept)
		}
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("a file that is not a dated log was deleted")
	}
}

// spec: harness / Subscription usage readings
func TestReadClaude(t *testing.T) {
	isolateHome(t)
	now := time.Unix(5000, 0)
	if h := readClaude(now); h.Status != StatusUnknown || !strings.Contains(h.Reason, "no reading yet") || h.ReadAt != nil {
		t.Fatalf("no log: %+v", h)
	}
	writeClaudeLog(t, now, line(t0, `{"five_hour":{"used_percentage":50,"resets_at":5000}}`))
	if h := readClaude(now); h.Status != StatusUnknown || !strings.Contains(h.Reason, "no current window") {
		t.Fatalf("expired at exactly resets_at: %+v", h)
	}
	writeClaudeLog(t, now,
		line(time.Date(2026, 12, 9, 10, 5, 0, 0, time.UTC), `{"spend_limit":{"used_percentage":0,"resets_at":9000}}`),
		line(time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC), `{"seven_day":{"used_percentage":41.5,"resets_at":6000}}`),
		line(time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC), `{"five_hour":{"used_percentage":50,"resets_at":4999}}`))
	h := readClaude(now)
	if h.Status != StatusOK || h.Stability != "documented" || len(h.Windows) != 2 {
		t.Fatalf("ok reading: %+v", h)
	}
	// Order is five_hour, seven_day, spend_limit; five_hour expired; read_at is the oldest shown first-seen time.
	if h.Windows[0].Window != "seven_day" || *h.Windows[0].UsedPercent != 41.5 || !h.Windows[0].ResetsAt.Equal(time.Unix(6000, 0)) ||
		h.Windows[1].Window != "spend_limit" || *h.Windows[1].UsedPercent != 0 {
		t.Fatalf("windows = %+v", h.Windows)
	}
	if !h.ReadAt.Equal(time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("read_at = %v", h.ReadAt)
	}
	if err := os.Chmod(logPath(cacheDir(), now), 0); err != nil {
		t.Fatal(err)
	}
	if h := readClaude(now); h.Status != StatusUnknown || !strings.Contains(h.Reason, "unreadable") {
		t.Fatalf("unreadable log: %+v", h)
	}
}

func runState(t *testing.T, command string) string {
	t.Helper()
	s := wrapState{V: 1, File: stateAbsent, StatusLine: stateAbsent}
	if command != "" {
		s = wrapState{V: 1, Raw: string(jsonString(command)), File: statePresent, StatusLine: statePresent, SHA: "00"}
	}
	return s.encode()
}

// shDirect runs command the way task 2.0 observed Claude Code doing it, for comparison.
func shDirect(t *testing.T, command string, stdin []byte) (stdout, stderr string, code int, sig syscall.Signal) {
	t.Helper()
	var o, e bytes.Buffer
	cmd := execSh(command)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(stdin), &o, &e
	err := cmd.Run()
	code, sig = 0, 0
	if err != nil {
		ws := cmd.ProcessState.Sys().(syscall.WaitStatus)
		if ws.Signaled() {
			code, sig = 128+int(ws.Signal()), ws.Signal()
		} else {
			code = ws.ExitStatus()
		}
	}
	return o.String(), e.String(), code, sig
}

// The wrapper's stdout, stderr and exit status equal the command's own run by /bin/sh -c on the same stdin, and
// logging (valid, invalid, oversized) never changes them.
//
// spec: harness / Claude Code status line wrapper
func TestRunMatchesDirectInvocation(t *testing.T) {
	valid := payload(t, "s", map[string][2]float64{"seven_day": {45, 4e9}})
	big := bytes.Repeat([]byte("x"), 2<<20)
	// Valid JSON followed by 2 MiB of padding: the value is complete at its closing brace, so it is logged. A value
	// itself larger than the 1 MiB cap is passed through but not logged.
	bigValid := append(append([]byte{}, valid...), bytes.Repeat([]byte(" "), 2<<20)...)
	hugeValue := []byte(`{"session_id":"` + strings.Repeat("x", 2<<20) + `"}`)
	cases := []struct {
		name, command string
		stdin         []byte
		logged        bool
	}{
		{"stdin, stderr and exit 3", `printf '[%s]' "$(cat)"; echo err >&2; exit 3`, valid, true},
		{"inline syntax", `a=1; [ "$a" = 1 ] && echo yes | tr y Y; echo "$0"`, valid, true},
		{"invalid payload", `cat; echo`, []byte("not json"), false},
		{"oversized payload", `cat`, big, false},
		{"valid payload with oversized padding", `cat | wc -c`, bigValid, true},
		{"value over the cap", `cat | wc -c`, hugeValue, false},
		{"never reads stdin", `echo done`, big, false},
		{"never reads a valid payload larger than a pipe", `echo done`, append(bytes.Repeat([]byte(" "), 200<<10), valid...), true},
		{"killed by a signal", `cat >/dev/null; echo before; kill -9 $$`, valid, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolateHome(t)
			appendWait = 5 * time.Second // generous here: the bound itself is tested below
			t.Cleanup(func() { appendWait = 20 * time.Millisecond })
			wo, we, wc, ws := shDirect(t, tc.command, tc.stdin)
			var o, e bytes.Buffer
			code, sig := RunStatusLine(runState(t, tc.command), bytes.NewReader(tc.stdin), &o, &e, func() time.Time { return t0 })
			if o.String() != wo || e.String() != we || code != wc || sig != ws {
				t.Fatalf("run = (%d, %v, %q, %q), direct = (%d, %v, %q, %q)", code, sig, trim(o.String()), e.String(), wc, ws, trim(wo), we)
			}
			if logged := len(logLines(t, t0)) == 1; logged != tc.logged {
				t.Fatalf("logged = %v for %s", logged, tc.name)
			}
		})
	}
}

func trim(s string) string {
	if len(s) > 80 {
		return s[:80] + "..."
	}
	return s
}

// spec: harness / Claude Code status line wrapper
func TestRunUnwritableLogChangesNothing(t *testing.T) {
	home := isolateHome(t)
	blocker := filepath.Join(home, "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", blocker) // the log directory would sit under a regular file
	t.Setenv("XDG_CACHE_HOME", blocker)
	var o, e bytes.Buffer
	cmd := `cat; exit 4`
	code, _ := RunStatusLine(runState(t, cmd), bytes.NewReader([]byte(`{"x":1}`)), &o, &e, time.Now)
	if code != 4 || o.String() != `{"x":1}` || e.Len() != 0 {
		t.Fatalf("run = %d %q %q", code, o.String(), e.String())
	}
}

// spec: harness / Claude Code status line wrapper
func TestRunWithoutUserCommandPrintsNothing(t *testing.T) {
	isolateHome(t)
	var o, e bytes.Buffer
	code, sig := RunStatusLine(runState(t, ""), bytes.NewReader(payload(t, "s", map[string][2]float64{"five_hour": {7, 4e9}})), &o, &e, func() time.Time { return t0 })
	if code != 0 || sig != 0 || o.Len() != 0 || e.Len() != 0 {
		t.Fatalf("run = %d %v %q %q", code, sig, o.String(), e.String())
	}
	if kept, _, _ := readLog(t0); kept["five_hour"].UsedPercentage != 7 {
		t.Fatalf("not logged: %+v", kept)
	}
}

func execSh(command string) *exec.Cmd { return exec.Command("/bin/sh", "-c", command) }

// stampWriter records when its first byte arrived: the command's last act is to print one byte, so this is an
// observation of the command's exit independent of run's own timing.
type stampWriter struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	when time.Time
}

func (w *stampWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.when.IsZero() {
		w.when = time.Now()
	}
	return w.buf.Write(p)
}

// boundSlack is the scheduling tolerance on top of the 20 ms bound: wide enough for a loaded CI runner under -race,
// and below the 180 ms extra a tenfold bound (200 ms) would add, so an excessive finite wait fails as well as an
// infinite one.
const boundSlack = 100 * time.Millisecond

// Review R3 on PR #753: with the append blocked, run returns at least appendWait (20 ms) and at most appendWait plus
// boundSlack after the command's observed exit (after run's start, with no command), with output and status
// unchanged, and the reading is dropped. Round 2: the bound is asserted, not only a hang.
//
// spec: harness / Claude Code status line wrapper
func TestRunDoesNotWaitPastTheBound(t *testing.T) {
	if appendWait != 20*time.Millisecond {
		t.Fatalf("appendWait = %v, want the approved 20 ms", appendWait)
	}
	cases := []struct {
		name, command, out string
		code               int
	}{
		{"exits at once without reading stdin", `printf x; exit 0`, "x", 0},
		{"reads stdin", `cat >/dev/null; printf x; exit 5`, "x", 5},
		{"no user command", "", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolateHome(t)
			release := make(chan struct{})
			entered := make(chan struct{}, 1)
			beforeAppend = func() { entered <- struct{}{}; <-release }
			t.Cleanup(func() { beforeAppend = nil })
			type result struct {
				code          int
				out           string
				exited, ended time.Time
			}
			done := make(chan result, 1)
			go func() {
				var o stampWriter
				var e bytes.Buffer
				stdin := payload(t, "s", map[string][2]float64{"five_hour": {7, 4e9}})
				start := time.Now()
				code, _ := RunStatusLine(runState(t, tc.command), bytes.NewReader(stdin), &o, &e, func() time.Time { return t0 })
				ended := time.Now()
				exited := o.when
				if tc.command == "" {
					exited = start
				}
				done <- result{code, o.buf.String(), exited, ended}
			}()
			select {
			case r := <-done:
				if r.code != tc.code || r.out != tc.out {
					t.Errorf("run = %d %q, want %d %q", r.code, r.out, tc.code, tc.out)
				}
				if wait := r.ended.Sub(r.exited); wait < appendWait || wait > appendWait+boundSlack {
					t.Errorf("run returned %v after the command's exit, want between %v and %v", wait, appendWait, appendWait+boundSlack)
				}
			case <-time.After(3 * time.Second):
				t.Error("run waited on the blocked append")
			}
			if lines := logLines(t, t0); lines != nil {
				t.Errorf("logged while the append was blocked: %v", lines)
			}
			<-entered
			close(release)
			// Let the abandoned append land before the temporary home is removed.
			for deadline := time.Now().Add(3 * time.Second); logLines(t, t0) == nil && time.Now().Before(deadline); {
				time.Sleep(5 * time.Millisecond)
			}
		})
	}
}

// The payload is logged at its closing brace, while the command runs, even though the host has not closed stdin.
// Before the fix, run read stdin to EOF before logging and so waited on the host.
//
// spec: harness / Claude Code status line wrapper
func TestRunLogsBeforeStdinCloses(t *testing.T) {
	isolateHome(t)
	pr, pw := io.Pipe()
	defer pw.Close()
	go func() { _, _ = pw.Write(payload(t, "s", map[string][2]float64{"five_hour": {7, 4e9}})) }()
	done := make(chan int, 1)
	go func() {
		var o, e bytes.Buffer
		code, _ := RunStatusLine(runState(t, `sleep 0.3`), pr, &o, &e, func() time.Time { return t0 })
		done <- code
	}()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("code = %d", code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("run waited for stdin to close")
	}
	if kept, _, _ := readLog(t0); kept["five_hour"].UsedPercentage != 7 {
		t.Fatalf("not logged before stdin closed: %+v", kept)
	}
}

// #765: an append run stopped waiting for still writes under the cache directory of run's start, not under the one
// HOME points at when it finally writes (on macOS the cache ignores XDG_CACHE_HOME), and it counts as pending until it
// ends. Expected paths are literals from os.UserCacheDir's documented rule per platform.
//
// spec: harness / Claude Code status line wrapper
func TestRunAppendsWhereItStarted(t *testing.T) {
	first := isolateHome(t)
	release := make(chan struct{})
	entered := make(chan struct{}, 1)
	beforeAppend = func() { entered <- struct{}{}; <-release }
	t.Cleanup(func() { beforeAppend = nil })
	var o, e bytes.Buffer
	stdin := payload(t, "s", map[string][2]float64{"five_hour": {7, 4e9}})
	if code, _ := RunStatusLine(runState(t, ""), bytes.NewReader(stdin), &o, &e, func() time.Time { return t0 }); code != 0 {
		t.Fatalf("code = %d", code)
	}
	<-entered
	if appendsSettled(50 * time.Millisecond) {
		t.Error("a blocked append counted as settled")
	}
	second := t.TempDir()
	t.Setenv("HOME", second)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(second, ".cache"))
	close(release)
	if !appendsSettled(3 * time.Second) {
		t.Fatal("append did not finish after release")
	}
	want := filepath.Join(first, ".cache", "ateam", "claude-statusline-2026-12-09.jsonl")
	if runtime.GOOS == "darwin" {
		want = filepath.Join(first, "Library", "Caches", "ateam", "claude-statusline-2026-12-09.jsonl")
	}
	if data, err := os.ReadFile(want); err != nil || !strings.Contains(string(data), `"used_percentage":7`) {
		t.Errorf("log at the start directory %s: %q, %v", want, data, err)
	}
	_ = filepath.WalkDir(second, func(path string, d os.DirEntry, err error) error {
		if err == nil && path != second {
			t.Errorf("append wrote under the later HOME: %s", path)
		}
		return nil
	})
}
