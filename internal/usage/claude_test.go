package usage

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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

func readCache(t *testing.T) claudeCache {
	t.Helper()
	var c claudeCache
	data, err := os.ReadFile(claudeCachePath())
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// History table, expected values written from the D4 rule: per window the later resets_at wins, then the higher
// share; an equal figure keeps its first-seen time; a lower or older figure from an idle session changes nothing.
//
// spec: harness / Claude Code status line wrapper
func TestMergeKeepsNewestFigure(t *testing.T) {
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
	}
	var c claudeCache
	for i, s := range steps {
		raw, _ := json.Marshal(map[string]any{"used_percentage": s.used, "resets_at": s.r})
		mergePayload(&c, statusPayload{RateLimits: map[string]json.RawMessage{"five_hour": raw}}, t0.Add(s.at))
		got := c.Windows["five_hour"]
		if got.UsedPercentage != s.want.UsedPercentage || got.ResetsAt != s.want.ResetsAt || !got.SeenAt.Equal(s.want.SeenAt) {
			t.Fatalf("step %d: kept %+v, want %+v", i, got, s.want)
		}
	}
	// An equal figure seen earlier (arriving late) moves first-seen back: the join's result does not depend on order.
	raw, _ := json.Marshal(map[string]any{"used_percentage": 120, "resets_at": 2000})
	mergePayload(&c, statusPayload{RateLimits: map[string]json.RawMessage{"five_hour": raw}}, t0.Add(5*time.Minute))
	if got := c.Windows["five_hour"].SeenAt; !got.Equal(t0.Add(5 * time.Minute)) {
		t.Fatalf("seen_at = %v, want the earlier sighting", got)
	}
}

// spec: harness / Claude Code status line wrapper
func TestMergeSkipsMalformedWindowsOnly(t *testing.T) {
	var c claudeCache
	p := statusPayload{RateLimits: map[string]json.RawMessage{
		"five_hour":   json.RawMessage(`{"used_percentage": -1, "resets_at": 1000}`),
		"seven_day":   json.RawMessage(`{"used_percentage": 40, "resets_at": 2000}`),
		"spend_limit": json.RawMessage(`{"used_percentage": "40", "resets_at": 2000}`),
		"other":       json.RawMessage(`{"used_percentage": 1, "resets_at": 2000}`),
	}}
	mergePayload(&c, p, t0)
	for _, bad := range []string{`{"used_percentage": 1, "resets_at": 0}`, `{"used_percentage": 1, "resets_at": 1.5}`,
		`{"used_percentage": 1}`, `{"resets_at": 5}`, `null`, `{"used_percentage": 1, "resets_at": 999999999999}`} {
		mergePayload(&c, statusPayload{RateLimits: map[string]json.RawMessage{"five_hour": json.RawMessage(bad)}}, t0)
	}
	if len(c.Windows) != 1 || c.Windows["seven_day"].UsedPercentage != 40 {
		t.Fatalf("windows = %+v, want only seven_day 40", c.Windows)
	}
}

// spec: harness / Claude Code status line wrapper
func TestMergeKeepsSessionSnapshotsAndPrunes(t *testing.T) {
	var c claudeCache
	mergePayload(&c, statusPayload{SessionID: "old", ContextWindow: json.RawMessage(`{"a":1}`)}, t0)
	mergePayload(&c, statusPayload{SessionID: "s", CWD: "/w", ContextWindow: json.RawMessage(`{"total_input_tokens":5,"current_usage":null}`)}, t0.Add(time.Hour))
	mergePayload(&c, statusPayload{SessionID: "s", ContextWindow: json.RawMessage(`{"total_input_tokens":1}`)}, t0.Add(30*time.Minute)) // older, ignored
	if got := string(c.Sessions["s"].ContextWindow); got != `{"total_input_tokens":5,"current_usage":null}` {
		t.Fatalf("snapshot = %s", got)
	}
	mergePayload(&c, statusPayload{SessionID: "new"}, t0.Add(7*24*time.Hour+time.Second))
	if _, ok := c.Sessions["old"]; ok {
		t.Fatal("a session older than 7 days was kept")
	}
	if _, ok := c.Sessions["s"]; !ok {
		t.Fatal("a session younger than 7 days was pruned")
	}
	b, _ := json.Marshal(c)
	if !bytes.Contains(b, []byte(`"current_usage":null`)) {
		t.Fatalf("null not kept: %s", b)
	}
}

// Two writers forced to overlap: A has read the cache and pauses; B starts. With the lock, B waits and merges after
// A, so both readings and both sessions survive. Without it, B writes first and A's stale-based write loses B's.
// Reference: the join of both payloads, written from the rule.
//
// spec: harness / Claude Code status line wrapper
func TestCacheSerializesConcurrentWriters(t *testing.T) {
	isolateHome(t)
	cacheLockWait = 5 * time.Second
	t.Cleanup(func() { cacheLockWait = 100 * time.Millisecond; betweenCacheReadAndWrite = nil })
	if err := cachePayload(payload(t, "z", map[string][2]float64{"five_hour": {10, 4e9}}), t0); err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	betweenCacheReadAndWrite = func() {
		first := false
		once.Do(func() { first = true })
		if first {
			close(entered)
			<-release
		}
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(1)
	go func() {
		defer wg.Done()
		errs[0] = cachePayload(payload(t, "a", map[string][2]float64{"five_hour": {40, 4e9}}), t0.Add(time.Minute))
	}()
	<-entered
	wg.Add(1)
	go func() {
		defer wg.Done()
		errs[1] = cachePayload(payload(t, "b", map[string][2]float64{"seven_day": {20, 4e9}}), t0.Add(2*time.Minute))
	}()
	time.Sleep(100 * time.Millisecond) // B is now blocked on the lock, or (without one) has written
	close(release)
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatal(errs)
	}
	c := readCache(t)
	if c.Windows["five_hour"].UsedPercentage != 40 || c.Windows["seven_day"].UsedPercentage != 20 {
		t.Fatalf("windows = %+v, want five_hour 40 and seven_day 20", c.Windows)
	}
	for _, id := range []string{"z", "a", "b"} {
		if _, ok := c.Sessions[id]; !ok {
			t.Fatalf("session %s lost: %+v", id, c.Sessions)
		}
	}
}

// spec: harness / Claude Code status line wrapper
func TestCacheSkipsWhenLockNotObtainedInTime(t *testing.T) {
	isolateHome(t)
	unlock, err := lockFile(claudeCachePath()+".lock", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	start := time.Now()
	err = cachePayload(payload(t, "a", map[string][2]float64{"five_hour": {1, 4e9}}), t0)
	if err == nil || time.Since(start) > time.Second {
		t.Fatalf("cachePayload = %v after %v, want a skip within the 100 ms wait", err, time.Since(start))
	}
	if _, err := os.Stat(claudeCachePath()); !os.IsNotExist(err) {
		t.Fatalf("cache written despite the held lock: %v", err)
	}
}

// spec: harness / Subscription usage readings
func TestReadClaude(t *testing.T) {
	isolateHome(t)
	now := time.Unix(5000, 0)
	if h := readClaude(now); h.Status != StatusUnknown || !strings.Contains(h.Reason, "no reading yet") || h.ReadAt != nil {
		t.Fatalf("no cache: %+v", h)
	}
	if err := os.MkdirAll(filepath.Dir(claudeCachePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(s string) {
		if err := os.WriteFile(claudeCachePath(), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"windows":`)
	if h := readClaude(now); h.Status != StatusUnknown || !strings.Contains(h.Reason, "unparseable") {
		t.Fatalf("corrupt cache: %+v", h)
	}
	write(`{"windows":{"five_hour":{"used_percentage":50,"resets_at":5000,"seen_at":"2026-12-09T10:00:00Z"}}}`)
	if h := readClaude(now); h.Status != StatusUnknown || !strings.Contains(h.Reason, "no current window") {
		t.Fatalf("expired at exactly resets_at: %+v", h)
	}
	write(`{"windows":{
		"spend_limit":{"used_percentage":0,"resets_at":9000,"seen_at":"2026-12-09T10:05:00Z"},
		"seven_day":{"used_percentage":41.5,"resets_at":6000,"seen_at":"2026-12-09T09:00:00Z"},
		"five_hour":{"used_percentage":50,"resets_at":4999,"seen_at":"2026-12-09T08:00:00Z"}}}`)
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
// caching (valid, invalid, oversized, unwritable) never changes them.
//
// spec: harness / Claude Code status line wrapper
func TestRunMatchesDirectInvocation(t *testing.T) {
	valid := payload(t, "s", map[string][2]float64{"seven_day": {45, 4e9}})
	big := bytes.Repeat([]byte("x"), 2<<20)
	// Valid JSON padded with spaces. Over the 1 MiB cap it is passed through but not cached, though its first MiB
	// alone would still parse (trailing padding). At 900 KiB with leading padding, so any truncation fails to parse,
	// it is still cached when the command never reads stdin and the pipe fills.
	bigValid := append(append([]byte{}, valid...), bytes.Repeat([]byte(" "), 2<<20)...)
	midValid := append(bytes.Repeat([]byte(" "), 900<<10), valid...)
	cases := []struct {
		name, command string
		stdin         []byte
		cached        bool
	}{
		{"stdin, stderr and exit 3", `printf '[%s]' "$(cat)"; echo err >&2; exit 3`, valid, true},
		{"inline syntax", `a=1; [ "$a" = 1 ] && echo yes | tr y Y; echo "$0"`, valid, true},
		{"invalid payload", `cat; echo`, []byte("not json"), false},
		{"oversized payload", `cat`, big, false},
		{"oversized valid payload", `cat | wc -c`, bigValid, false},
		{"never reads stdin", `echo done`, big, false},
		{"never reads a valid payload", `echo done`, midValid, true},
		{"killed by a signal", `echo before; kill -9 $$`, valid, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolateHome(t)
			wo, we, wc, ws := shDirect(t, tc.command, tc.stdin)
			var o, e bytes.Buffer
			code, sig := RunStatusLine(runState(t, tc.command), bytes.NewReader(tc.stdin), &o, &e, func() time.Time { return t0 })
			if o.String() != wo || e.String() != we || code != wc || sig != ws {
				t.Fatalf("run = (%d, %v, %q, %q), direct = (%d, %v, %q, %q)", code, sig, trim(o.String()), e.String(), wc, ws, trim(wo), we)
			}
			_, err := os.Stat(claudeCachePath())
			if cached := err == nil; cached != tc.cached {
				t.Fatalf("cached = %v for %s", cached, tc.name)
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
func TestRunUnwritableCacheChangesNothing(t *testing.T) {
	home := isolateHome(t)
	blocker := filepath.Join(home, "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", blocker) // the cache directory would sit under a regular file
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
	if c := readCache(t); c.Windows["five_hour"].UsedPercentage != 7 {
		t.Fatalf("not cached: %+v", c)
	}
}

func execSh(command string) *exec.Cmd { return exec.Command("/bin/sh", "-c", command) }

// Persisted cache records are validated on read like payload windows (review R2 on PR #753): any invalid window
// makes claude unknown as a whole, never a fabricated 0, a negative share or an unencodable time.
//
// spec: harness / Subscription usage readings
func TestReadClaudeRejectsInvalidCacheRecords(t *testing.T) {
	isolateHome(t)
	if err := os.MkdirAll(filepath.Dir(claudeCachePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(5000, 0)
	const seen = `"seen_at":"2026-12-09T10:00:00Z"`
	const good = `"seven_day":{"used_percentage":10,"resets_at":6000,` + seen + `}`
	bad := map[string]string{
		"missing figure":     `{"windows":{"five_hour":{"resets_at":6000,` + seen + `}}}`,
		"null figure":        `{"windows":{"five_hour":{"used_percentage":null,"resets_at":6000,` + seen + `}}}`,
		"negative figure":    `{"windows":{"five_hour":{"used_percentage":-5,"resets_at":6000,` + seen + `}}}`,
		"string figure":      `{"windows":{"five_hour":{"used_percentage":"5","resets_at":6000,` + seen + `}}}`,
		"unencodable reset":  `{"windows":{"five_hour":{"used_percentage":5,"resets_at":999999999999,` + seen + `}}}`,
		"missing reset":      `{"windows":{"five_hour":{"used_percentage":5,` + seen + `}}}`,
		"missing seen_at":    `{"windows":{"five_hour":{"used_percentage":5,"resets_at":6000}}}`,
		"zero seen_at":       `{"windows":{"five_hour":{"used_percentage":5,"resets_at":6000,"seen_at":"0001-01-01T00:00:00Z"}}}`,
		"mixed valid/broken": `{"windows":{` + good + `,"five_hour":{"used_percentage":-1,"resets_at":6000,` + seen + `}}}`,
		"window not object":  `{"windows":{"five_hour":3}}`,
	}
	for name, cache := range bad {
		if err := os.WriteFile(claudeCachePath(), []byte(cache), 0o600); err != nil {
			t.Fatal(err)
		}
		h := readClaude(now)
		if h.Status != StatusUnknown || h.Windows != nil || h.ReadAt != nil {
			t.Errorf("%s: %+v, want unknown with no figure", name, h)
		}
		if _, err := json.Marshal(Report{Hosts: []Host{h}}); err != nil {
			t.Errorf("%s: report does not encode: %v", name, err)
		}
	}
	// Valid edge figures stay ok: 0 and above 100.
	ok := `{"windows":{"five_hour":{"used_percentage":0,"resets_at":6000,` + seen + `},"seven_day":{"used_percentage":120,"resets_at":6000,` + seen + `}}}`
	if err := os.WriteFile(claudeCachePath(), []byte(ok), 0o600); err != nil {
		t.Fatal(err)
	}
	if h := readClaude(now); h.Status != StatusOK || *h.Windows[0].UsedPercent != 0 || *h.Windows[1].UsedPercent != 120 {
		t.Fatalf("valid edges: %+v", h)
	}
}

// A corrupt cache is replaced, never partly merged: a record decoded before the parse error does not survive, and an
// invalid window in an otherwise readable cache is dropped (review R2 on PR #753).
//
// spec: harness / Claude Code status line wrapper
func TestCachePayloadDiscardsCorruptState(t *testing.T) {
	isolateHome(t)
	if err := os.MkdirAll(filepath.Dir(claudeCachePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	const seen = `"seen_at":"2026-12-09T10:00:00Z"`
	for name, cache := range map[string]string{
		"parse error after a window": `{"windows":{"five_hour":{"used_percentage":50,"resets_at":4000000000,` + seen + `}},"sessions":"bad"}`,
		"invalid window":             `{"windows":{"five_hour":{"used_percentage":-50,"resets_at":4000000000,` + seen + `}}}`,
	} {
		if err := os.WriteFile(claudeCachePath(), []byte(cache), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := cachePayload(payload(t, "s", map[string][2]float64{"seven_day": {20, 4e9}}), t0); err != nil {
			t.Fatal(err)
		}
		c := readCache(t)
		if _, ok := c.Windows["five_hour"]; ok || c.Windows["seven_day"].UsedPercentage != 20 {
			t.Fatalf("%s: windows = %+v, want only the new seven_day", name, c.Windows)
		}
	}
}
