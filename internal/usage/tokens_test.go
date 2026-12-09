package usage

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The worktrees every token test reports on: a main checkout and two linked worktrees whose paths share a prefix.
var testWorktrees = []string{"/w", "/w/.worktrees/a", "/w/.worktrees/ab"}

// tokenHome points Claude Code and Codex at empty folders under a fresh temp dir and returns them.
func tokenHome(t *testing.T) (projects, sessions string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(root, "claude"))
	t.Setenv("CODEX_HOME", filepath.Join(root, "codex"))
	return filepath.Join(root, "claude", "projects"), filepath.Join(root, "codex", "sessions")
}

func writeFile(t *testing.T, path string, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func copyFixture(t *testing.T, name, dst string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "tokens", name))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dst, string(b))
}

func readTokens(t *testing.T) TokenReport {
	t.Helper()
	return NewReader().Tokens(context.Background(), testWorktrees)
}

func hostOf(t *testing.T, rep TokenReport, path, host string) TokenHost {
	t.Helper()
	for _, w := range rep.Worktrees {
		if w.Path != path {
			continue
		}
		for _, h := range w.Hosts {
			if h.Host == host {
				return h
			}
		}
	}
	t.Fatalf("no %s host for %s in %+v", host, path, rep)
	return TokenHost{}
}

func val(p *int64) string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprint(*p)
}

// counts renders a host's five counts as input/cacheWrite/cacheRead/cached/output, "nil" when not recorded.
func counts(h TokenHost) string {
	return strings.Join([]string{val(h.InputTokens), val(h.CacheCreationInputTokens), val(h.CacheReadInputTokens), val(h.CachedInputTokens), val(h.OutputTokens)}, "/")
}

// spec: harness / Per-run token counts on the board
func TestTokensRecordedFixtures(t *testing.T) {
	projects, sessions := tokenHome(t)
	// Recorded 2026-12-09 from Claude Code 2.1.340 and Codex CLI on this machine, trimmed to the fields read; folders
	// rewritten to /w paths. The session file holds one response split over three lines (ids ...LL7W...) made in
	// worktree a, one response in a's subfolder ui, and one in /w.
	copyFixture(t, "claude-session.jsonl", filepath.Join(projects, "-w", "00698827-4a7f-496b-a33e-47e6c6b58b23.jsonl"))
	copyFixture(t, "claude-subagent.jsonl", filepath.Join(projects, "-w", "00698827-4a7f-496b-a33e-47e6c6b58b23", "subagents", "agent-a1.jsonl"))
	// The Codex session starts in worktree a, totals 23773 then 49370 input, and moves to /w in between.
	copyFixture(t, "codex-rollout.jsonl", filepath.Join(sessions, "2026", "12", "09", "rollout-a.jsonl"))
	rep := readTokens(t)

	// Worktree a, Claude Code by hand: split response 2/2763/63179/314 once, ui response 2/6708/46160/263,
	// subagent 2/4146/0/319 -> input 6, cache write 13617, cache read 109339, output 896; two sessions.
	a := hostOf(t, rep, "/w/.worktrees/a", "claude")
	if a.Status != StatusOK || counts(a) != "6/13617/109339/nil/896" || a.Sessions != 2 || a.Stability != "observed format" {
		t.Fatalf("worktree a claude = %+v (%s)", a, counts(a))
	}
	if !a.ReadAt.Equal(time.Date(2026, 12, 8, 23, 30, 1, 922e6, time.UTC)) {
		t.Fatalf("worktree a claude read_at = %v, want the subagent's 2026-12-08T23:30:01.922Z", a.ReadAt)
	}
	// Codex counts the whole session where it started, with its last running total.
	ca := hostOf(t, rep, "/w/.worktrees/a", "codex")
	if ca.Status != StatusOK || counts(ca) != "49370/nil/nil/36864/230" || ca.Sessions != 1 {
		t.Fatalf("worktree a codex = %+v (%s)", ca, counts(ca))
	}
	if !ca.ReadAt.Equal(time.Date(2026, 12, 9, 16, 7, 43, 2e6, time.UTC)) {
		t.Fatalf("worktree a codex read_at = %v", ca.ReadAt)
	}
	// /w holds only its own response; none of worktree a's.
	m := hostOf(t, rep, "/w", "claude")
	if m.Status != StatusOK || counts(m) != "2/22693/23467/nil/144" || m.Sessions != 1 {
		t.Fatalf("/w claude = %+v (%s)", m, counts(m))
	}
	if mc := hostOf(t, rep, "/w", "codex"); mc.Status != StatusUnknown || mc.Reason != "no Codex session found in this worktree" || counts(mc) != "nil/nil/nil/nil/nil" {
		t.Fatalf("/w codex = %+v", mc)
	}
	// ab shares a's prefix but not its path components.
	if ab := hostOf(t, rep, "/w/.worktrees/ab", "claude"); ab.Status != StatusUnknown || ab.Reason != "no Claude Code session found in this worktree" {
		t.Fatalf("ab claude = %+v", ab)
	}
}

// spec: harness / Per-run token counts on the board
func TestTokensHostsReportedIndependently(t *testing.T) {
	projects, sessions := tokenHome(t)
	copyFixture(t, "claude-subagent.jsonl", filepath.Join(projects, "-w", "s.jsonl"))
	copyFixture(t, "codex-rollout.jsonl", filepath.Join(sessions, "rollout-a.jsonl"))
	rep := readTokens(t)
	for _, w := range rep.Worktrees {
		var names []string
		for _, h := range w.Hosts {
			names = append(names, h.Host)
		}
		if strings.Join(names, ",") != "claude,codex,antigravity,gemini" {
			t.Fatalf("%s hosts = %v", w.Path, names)
		}
		for _, h := range w.Hosts[2:] {
			if h.Status != StatusUnknown || h.Reason != "per-run token source not implemented" || h.ReadAt != nil || counts(h) != "nil/nil/nil/nil/nil" {
				t.Fatalf("%s %s = %+v", w.Path, h.Host, h)
			}
		}
	}
	// Worktree a has both hosts' figures, and still shows the two unknowns.
	if hostOf(t, rep, "/w/.worktrees/a", "claude").Status != StatusOK || hostOf(t, rep, "/w/.worktrees/a", "codex").Status != StatusOK {
		t.Fatalf("worktree a should carry both hosts: %+v", rep.Worktrees[1])
	}
}

func claudeLine(id, session, cwd, ts, usage string) string {
	return `{"type":"assistant","cwd":"` + cwd + `","sessionId":"` + session + `","timestamp":"` + ts + `","message":{"id":"` + id + `","usage":` + usage + `}}`
}

func codexMeta(cwd string) string {
	return `{"timestamp":"2026-12-09T10:00:00Z","type":"session_meta","payload":{"id":"s","cwd":"` + cwd + `"}}`
}

func codexTotal(ts, total string) string {
	return `{"timestamp":"` + ts + `","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":` + total + `},"rate_limits":null}}`
}

// spec: harness / Per-run token counts on the board
func TestTokensRecordedZeroAndAbsent(t *testing.T) {
	projects, sessions := tokenHome(t)
	// One response records cache read 0 and no cache write at all; the second records both.
	writeFile(t, filepath.Join(projects, "-w", "s.jsonl"),
		claudeLine("m1", "s", "/w", "2026-12-09T10:00:00Z", `{"input_tokens":5,"cache_read_input_tokens":0,"output_tokens":7}`)+"\n"+
			claudeLine("m2", "s", "/w", "2026-12-09T10:01:00Z", `{"input_tokens":1,"cache_creation_input_tokens":3,"cache_read_input_tokens":0,"output_tokens":null}`)+"\n")
	writeFile(t, filepath.Join(sessions, "rollout-z.jsonl"), codexMeta("/w")+"\n"+
		codexTotal("2026-12-09T10:02:00Z", `{"input_tokens":10,"cached_input_tokens":0,"output_tokens":2}`)+"\n")
	rep := readTokens(t)
	// Cache write is missing on m1 and output is null on m2: both unknown, never a partial sum.
	if h := hostOf(t, rep, "/w", "claude"); h.Status != StatusOK || counts(h) != "6/nil/0/nil/nil" {
		t.Fatalf("claude = %+v (%s), want 6/nil/0/nil/nil", h, counts(h))
	}
	if h := hostOf(t, rep, "/w", "codex"); h.Status != StatusOK || counts(h) != "10/nil/nil/0/2" {
		t.Fatalf("codex = %+v (%s), want cached input a recorded 0", h, counts(h))
	}
}

// spec: harness / Per-run token counts on the board
func TestTokensDamage(t *testing.T) {
	good := claudeLine("ok", "s", "/w/.worktrees/ab", "2026-12-09T10:00:00Z", `{"input_tokens":1,"cache_creation_input_tokens":1,"cache_read_input_tokens":1,"output_tokens":1}`)
	cases := []struct {
		name, claude, codex string
		unknownIn           []string // worktrees whose damaged host reads unknown; the others keep their counts
		host, reason        string
	}{
		{
			name:      "negative count with a readable folder",
			claude:    good + "\n" + claudeLine("bad", "s", "/w/.worktrees/a", "2026-12-09T10:00:00Z", `{"input_tokens":-1}`) + "\n",
			unknownIn: []string{"/w/.worktrees/a"}, host: "claude", reason: "input_tokens is not a nonnegative integer: -1",
		},
		{
			name:      "fractional count",
			claude:    good + "\n" + claudeLine("bad", "s", "/w/.worktrees/a", "2026-12-09T10:00:00Z", `{"output_tokens":1.5}`) + "\n",
			unknownIn: []string{"/w/.worktrees/a"}, host: "claude", reason: "output_tokens is not a nonnegative integer",
		},
		{
			name:      "no message id",
			claude:    good + "\n" + claudeLine("", "s", "/w", "2026-12-09T10:00:00Z", `{"output_tokens":1}`) + "\n",
			unknownIn: []string{"/w"}, host: "claude", reason: "no message id",
		},
		{
			name:      "folder lost",
			claude:    good + "\n" + `{"type":"assistant","sessionId":"s","timestamp":"2026-12-09T10:00:00Z","message":{"id":"x","usage":{"output_tokens":1}}}` + "\n",
			unknownIn: testWorktrees, host: "claude", reason: "without a readable folder",
		},
		{
			name:      "unparseable assistant line",
			claude:    good + "\n" + `{"type":"assistant","cwd":"/w/.worktrees/a",` + "\n",
			unknownIn: testWorktrees, host: "claude", reason: "unparseable Claude Code transcript line",
		},
		{
			name:      "codex bad total in a placed session",
			codex:     codexMeta("/w/.worktrees/a") + "\n" + codexTotal("2026-12-09T10:00:00Z", `{"input_tokens":"many"}`) + "\n",
			unknownIn: []string{"/w/.worktrees/a"}, host: "codex", reason: "input_tokens is not a nonnegative integer",
		},
		{
			name:      "codex log without a session header",
			codex:     codexTotal("2026-12-09T10:00:00Z", `{"input_tokens":3}`) + "\n",
			unknownIn: testWorktrees, host: "codex", reason: "without a readable session header",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			projects, sessions := tokenHome(t)
			writeFile(t, filepath.Join(projects, "-w", "s.jsonl"), good+"\n"+tc.claude)
			writeFile(t, filepath.Join(sessions, "rollout-ok.jsonl"), codexMeta("/w/.worktrees/ab")+"\n"+codexTotal("2026-12-09T10:00:00Z", `{"input_tokens":4,"cached_input_tokens":0,"output_tokens":1}`)+"\n")
			if tc.codex != "" {
				writeFile(t, filepath.Join(sessions, "rollout-bad.jsonl"), tc.codex)
			}
			rep := readTokens(t)
			for _, w := range testWorktrees {
				h := hostOf(t, rep, w, tc.host)
				damaged := false
				for _, u := range tc.unknownIn {
					damaged = damaged || u == w
				}
				if damaged {
					if h.Status != StatusUnknown || !strings.Contains(h.Reason, tc.reason) || counts(h) != "nil/nil/nil/nil/nil" || h.ReadAt != nil {
						t.Fatalf("%s %s = %+v, want unknown containing %q and no figure", w, tc.host, h, tc.reason)
					}
				} else if w == "/w/.worktrees/ab" && h.Status != StatusOK {
					t.Fatalf("%s %s = %+v, want its counts kept", w, tc.host, h)
				}
			}
		})
	}
}

// spec: harness / Per-run token counts on the board
func TestTokensTornLastLineAndUnreadableFile(t *testing.T) {
	projects, _ := tokenHome(t)
	path := filepath.Join(projects, "-w", "s.jsonl")
	// A last line without its newline is still being written: skipped, not damage.
	writeFile(t, path, claudeLine("m1", "s", "/w", "2026-12-09T10:00:00Z", `{"input_tokens":1,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":1}`)+"\n"+`{"type":"assistant","cwd":"/w`)
	if h := hostOf(t, readTokens(t), "/w", "claude"); h.Status != StatusOK || counts(h) != "1/0/0/nil/1" {
		t.Fatalf("torn last line: %+v", h)
	}
	if os.Geteuid() == 0 {
		t.Skip("root reads unreadable files")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	for _, w := range testWorktrees {
		if h := hostOf(t, readTokens(t), w, "claude"); h.Status != StatusUnknown || !strings.Contains(h.Reason, "cannot read Claude Code transcript -w/s.jsonl") {
			t.Fatalf("%s with an unreadable transcript = %+v", w, h)
		}
	}
}

// spec: harness / Per-run token counts on the board
func TestTokenOwnerByPathComponents(t *testing.T) {
	for dir, want := range map[string]int{
		"/w":                   0,
		"/w/ui":                0,
		"/w/.worktrees/a":      1,
		"/w/.worktrees/a/x/y":  1,
		"/w/.worktrees/ab":     2,
		"/w/.worktrees/abc":    0, // inside /w, not inside ab
		"/wx":                  -1,
		"/elsewhere":           -1,
		"/w/.worktrees/ab/../": 0, // not cleaned here: the readers clean folders before matching
	} {
		if dir == "/w/.worktrees/ab/../" {
			dir = filepath.Clean(dir)
		}
		if got := owner(testWorktrees, dir); got != want {
			t.Errorf("owner(%q) = %d, want %d", dir, got, want)
		}
	}
}

// spec: harness / Per-run token counts on the board
func TestFileMemoRescansOnlyChangedFiles(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	writeFile(t, a, "1\n")
	writeFile(t, b, "1\n")
	var m fileMemo[int]
	scans := map[string]int{}
	get := func(p string, now time.Time) { m.get(p, now, func() int { scans[p]++; return scans[p] }) }
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	get(a, now)
	get(b, now)
	get(a, now)
	get(b, now)
	if scans[a] != 1 || scans[b] != 1 {
		t.Fatalf("unchanged files rescanned: %v", scans)
	}
	writeFile(t, a, "1\n2\n") // appended: size changes
	get(a, now)
	get(b, now)
	if scans[a] != 2 || scans[b] != 1 {
		t.Fatalf("after appending to a: %v, want a rescanned once and b not", scans)
	}
	later := now.Add(memoKeep + time.Second)
	get(a, later) // b unused past memoKeep is dropped
	if _, kept := m.m[b]; kept {
		t.Fatal("an entry unused past memoKeep stays in memory")
	}
}

// history is one generated sequence of transcript and rollout edits with reads in between (protocol § 3: an
// order-dependent history). The reference model is computed from the generated events alone, never by parsing.
type history struct {
	projects, sessions string
	claudeFiles        map[string][]claudeEvent // file -> lines present
	codexFiles         map[string]codexHist
	clock              time.Time
	hits               map[string]int
}

type claudeEvent struct {
	id, session string
	dir         int // index into histDirs
	at          time.Time
	counts      [4]int64
	line        string
}

type codexHist struct {
	dir    int
	totals [][3]int64
	ats    []time.Time
}

// histDirs are the folders sessions work in, with the worktree each belongs to, written out by hand.
var histDirs = []struct {
	path  string
	owner int
}{{"/w", 0}, {"/w/ui", 0}, {"/w/.worktrees/a", 1}, {"/w/.worktrees/a/x", 1}, {"/w/.worktrees/ab", 2}, {"/w/.worktrees/abc", 0}, {"/x", -1}}

func (h *history) tick() time.Time {
	h.clock = h.clock.Add(time.Second)
	return h.clock
}

// rewrite writes a file's lines and stamps it with the history clock, so every edit changes the file's time.
func (h *history) rewrite(t *testing.T, path string, lines []string) {
	body := ""
	for _, l := range lines {
		body += l + "\n"
	}
	writeFile(t, path, body)
	at := h.tick()
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

func (h *history) claudePath(f string) string { return filepath.Join(h.projects, "-w", f) }
func (h *history) codexPath(f string) string  { return filepath.Join(h.sessions, f) }

func runHistory(t *testing.T, seed int64) map[string]int {
	projects, sessions := tokenHome(t)
	h := &history{projects: projects, sessions: sessions, claudeFiles: map[string][]claudeEvent{}, codexFiles: map[string]codexHist{},
		clock: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC), hits: map[string]int{}}
	rng := rand.New(rand.NewSource(seed))
	r := NewReader()
	r.now = func() time.Time { return h.clock }
	responses := map[string]claudeEvent{} // id -> the response's fixed folder, session and counts
	sessionDir := map[string]int{}
	for step := 0; step < 40; step++ {
		switch op := rng.Intn(10); {
		case op < 4: // a response line; ids repeat so a response is split across lines and files
			file := fmt.Sprintf("s%d.jsonl", rng.Intn(3))
			id := fmt.Sprintf("m%d", rng.Intn(8))
			ev, ok := responses[id]
			if !ok {
				session := strings.TrimSuffix(file, ".jsonl")
				if rng.Intn(4) == 0 { // the session moves to another folder
					sessionDir[session] = rng.Intn(len(histDirs))
				}
				ev = claudeEvent{id: id, session: session, dir: sessionDir[session]}
				for i := range ev.counts {
					ev.counts[i] = rng.Int63n(1000)
				}
				responses[id] = ev
			}
			ev.at = h.tick()
			ev.line = claudeLine(ev.id, ev.session, histDirs[ev.dir].path, ev.at.Format(time.RFC3339Nano),
				fmt.Sprintf(`{"input_tokens":%d,"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d,"output_tokens":%d}`, ev.counts[0], ev.counts[1], ev.counts[2], ev.counts[3]))
			h.claudeFiles[file] = append(h.claudeFiles[file], ev)
			h.writeClaude(t, file)
		case op < 6: // a Codex running total, created in a random folder
			file := fmt.Sprintf("rollout-%d.jsonl", rng.Intn(3))
			c, ok := h.codexFiles[file]
			if !ok {
				c.dir = rng.Intn(len(histDirs))
			}
			prev := [3]int64{}
			if n := len(c.totals); n > 0 {
				prev = c.totals[n-1]
			}
			c.totals = append(c.totals, [3]int64{prev[0] + rng.Int63n(100), prev[1] + rng.Int63n(50), prev[2] + rng.Int63n(10)})
			c.ats = append(c.ats, h.tick())
			h.codexFiles[file] = c
			h.writeCodex(t, file)
		case op < 7: // truncate a transcript to a prefix
			for file, lines := range h.claudeFiles {
				if len(lines) > 1 {
					h.claudeFiles[file] = lines[:rng.Intn(len(lines))]
					h.writeClaude(t, file)
					h.hits["truncate"]++
					break
				}
			}
		case op < 8: // remove a file
			for file := range h.claudeFiles {
				if err := os.Remove(h.claudePath(file)); err != nil {
					t.Fatal(err)
				}
				delete(h.claudeFiles, file)
				h.hits["remove"]++
				break
			}
		default:
			h.check(t, r)
		}
	}
	h.check(t, r)
	return h.hits
}

func (h *history) writeClaude(t *testing.T, file string) {
	var lines []string
	for _, ev := range h.claudeFiles[file] {
		lines = append(lines, ev.line)
	}
	h.rewrite(t, h.claudePath(file), lines)
}

func (h *history) writeCodex(t *testing.T, file string) {
	c := h.codexFiles[file]
	lines := []string{codexMeta(histDirs[c.dir].path)}
	for i, tot := range c.totals {
		lines = append(lines, codexTotal(c.ats[i].Format(time.RFC3339Nano), fmt.Sprintf(`{"input_tokens":%d,"cached_input_tokens":%d,"output_tokens":%d}`, tot[0], tot[1], tot[2])))
	}
	h.rewrite(t, h.codexPath(file), lines)
}

// check compares one read with the reference model: each response present in any file counts once for its
// folder's worktree, and its reading time is its latest line's; each Codex file counts its last total.
func (h *history) check(t *testing.T, r *Reader) {
	t.Helper()
	type want struct {
		sums     [5]int64
		sessions map[string]bool
		newest   time.Time
	}
	claude := make([]want, len(testWorktrees))
	codex := make([]want, len(testWorktrees))
	seen := map[string]claudeEvent{}
	for _, lines := range h.claudeFiles {
		for _, ev := range lines {
			if old, ok := seen[ev.id]; ok {
				h.hits["split"]++
				if !ev.at.After(old.at) {
					continue
				}
			}
			seen[ev.id] = ev
		}
	}
	for _, ev := range seen {
		o := histDirs[ev.dir].owner
		if o < 0 {
			h.hits["outside"]++
			continue
		}
		if histDirs[ev.dir].path == "/w/.worktrees/abc" {
			h.hits["prefix"]++
		}
		w := &claude[o]
		if w.sessions == nil {
			w.sessions = map[string]bool{}
		}
		w.sessions[ev.session] = true
		w.sums[0] += ev.counts[0]
		w.sums[1] += ev.counts[1]
		w.sums[2] += ev.counts[2]
		w.sums[4] += ev.counts[3]
		if ev.at.After(w.newest) {
			w.newest = ev.at
		}
	}
	for file, c := range h.codexFiles {
		o := histDirs[c.dir].owner
		if o < 0 || len(c.totals) == 0 {
			continue
		}
		w := &codex[o]
		if w.sessions == nil {
			w.sessions = map[string]bool{}
		}
		w.sessions[file] = true
		last := c.totals[len(c.totals)-1]
		w.sums[0] += last[0]
		w.sums[3] += last[1]
		w.sums[4] += last[2]
		if at := c.ats[len(c.ats)-1]; at.After(w.newest) {
			w.newest = at
		}
	}
	h.hits["read"]++
	r.tokHave = false // the minute's report cache is not under test; the per-file memo, kept across reads, is
	rep := r.Tokens(context.Background(), testWorktrees)
	for i, path := range testWorktrees {
		for _, side := range []struct {
			host   string
			want   want
			fields string
		}{
			{"claude", claude[i], fmt.Sprintf("%d/%d/%d/nil/%d", claude[i].sums[0], claude[i].sums[1], claude[i].sums[2], claude[i].sums[4])},
			{"codex", codex[i], fmt.Sprintf("%d/nil/nil/%d/%d", codex[i].sums[0], codex[i].sums[3], codex[i].sums[4])},
		} {
			got := hostOf(t, rep, path, side.host)
			if len(side.want.sessions) == 0 {
				if got.Status != StatusUnknown {
					t.Fatalf("%s %s = %+v, want unknown with no session", path, side.host, got)
				}
				continue
			}
			if got.Status != StatusOK || counts(got) != side.fields || got.Sessions != len(side.want.sessions) || !got.ReadAt.Equal(side.want.newest) {
				t.Fatalf("%s %s = %+v (%s), want %s, %d sessions, read at %v", path, side.host, got, counts(got), side.fields, len(side.want.sessions), side.want.newest)
			}
		}
	}
}

// spec: harness / Per-run token counts on the board
func TestTokenHistories(t *testing.T) {
	total := map[string]int{}
	for seed := int64(1); seed <= 60; seed++ {
		for k, v := range runHistory(t, seed) {
			total[k] += v
		}
	}
	// Boundary reach: the seeds must exercise each history the model is meant to check.
	for _, k := range []string{"read", "split", "truncate", "remove", "outside", "prefix"} {
		if total[k] == 0 {
			t.Fatalf("no seed reached %q: %v", k, total)
		}
	}
	t.Logf("seeds 1-60 reached %v", total)
}

// spec: harness / Per-run token counts on the board
func FuzzTokenHistories(f *testing.F) {
	for _, seed := range []int64{1, 7, 42} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, seed int64) { runHistory(t, seed) })
}

// Review R1 on PR #762: every complete line is judged, whatever its spacing, so a total is never known while a
// line that could hold a count was skipped or unreadable.
//
// spec: harness / Per-run token counts on the board
func TestTokensJudgeEveryCompleteLine(t *testing.T) {
	compact := claudeLine("m1", "s", "/w", "2026-12-09T10:00:00Z", `{"input_tokens":1,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":0}`)
	spaced := `{"type": "assistant", "cwd": "/w", "sessionId": "s", "timestamp": "2026-12-09T10:01:00Z", "message": {"id": "m2", "usage": {"input_tokens": 2, "cache_creation_input_tokens": 0, "cache_read_input_tokens": 0, "output_tokens": 0}}}`
	spacedBad := `{"type": "assistant", "cwd": "/w", "sessionId": "s", "timestamp": "2026-12-09T10:01:00Z", "message": {"id": "m3", "usage": {"input_tokens": -2}}}`
	user := `{"type":"user","cwd":"/w","sessionId":"s","message":{"role":"user","content":"input_tokens"}}`
	header := codexMeta("/w")
	total := codexTotal("2026-12-09T10:00:00Z", `{"input_tokens":1,"cached_input_tokens":0,"output_tokens":0}`)
	spacedTotal := `{"timestamp": "2026-12-09T10:02:00Z", "type": "event_msg", "payload": {"type": "token_count", "info": {"total_token_usage": {"input_tokens": 5, "cached_input_tokens": 0, "output_tokens": 0}}, "rate_limits": null}}`
	other := `{"timestamp":"2026-12-09T10:00:30Z","type":"response_item","payload":{"type":"message","content":"hi"}}`
	cases := []struct {
		name          string
		claude, codex []string
		host          string
		want          string // counts, or "unknown: <reason part>"
	}{
		{"compact and spaced responses both count", []string{compact, user, spaced}, nil, "claude", "3/0/0/nil/0"},
		{"spaced negative count is damage", []string{compact, spacedBad}, nil, "claude", "unknown: input_tokens is not a nonnegative integer"},
		{"complete line that lost its type", []string{compact, `{"cwd":"/w","message":`}, nil, "claude", "unknown: unparseable Claude Code transcript line"},
		{"object without a type", []string{compact, `{"cwd":"/w","message":{"id":"m9","usage":{"input_tokens":9}}}`}, nil, "claude", "unknown: Claude Code transcript line without a type"},
		{"null type", []string{compact, `{"type":null,"cwd":"/w","message":{"id":"m9","usage":{"input_tokens":9}}}`}, nil, "claude", "unknown: Claude Code transcript line without a type"},
		{"codex null type", nil, []string{header, total, `{"type":null,"payload":{"type":"message"}}`}, "codex", "unknown: Codex log line without a type"},
		{"codex spaced total counts", nil, []string{header, total, other, spacedTotal}, "codex", "5/nil/nil/0/0"},
		{"codex complete line that lost its type", nil, []string{header, total, `{"timestamp":"2026-12-09T10:01:00Z","payload":`}, "codex", "unknown: unparseable Codex log line"},
		{"codex object without a type", nil, []string{header, total, `{"timestamp":"2026-12-09T10:01:00Z","payload":{"type":"token_count"}}`}, "codex", "unknown: Codex log line without a type"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			projects, sessions := tokenHome(t)
			if tc.claude != nil {
				// The unterminated tail is still being written and stays exempt.
				writeFile(t, filepath.Join(projects, "-w", "s.jsonl"), strings.Join(tc.claude, "\n")+"\n"+`{"type":"assis`)
			}
			if tc.codex != nil {
				writeFile(t, filepath.Join(sessions, "rollout-s.jsonl"), strings.Join(tc.codex, "\n")+"\n"+`{"timestamp":`)
			}
			h := hostOf(t, readTokens(t), "/w", tc.host)
			if reason, unknownWant := strings.CutPrefix(tc.want, "unknown: "); unknownWant {
				if h.Status != StatusUnknown || !strings.Contains(h.Reason, reason) || counts(h) != "nil/nil/nil/nil/nil" {
					t.Fatalf("%s = %+v (%s), want unknown containing %q", tc.host, h, counts(h), reason)
				}
			} else if h.Status != StatusOK || counts(h) != tc.want {
				t.Fatalf("%s = %+v (%s), want ok %s", tc.host, h, counts(h), tc.want)
			}
		})
	}
}

// Review R2 on PR #762: a total the board cannot show exactly (past int64, or past JavaScript's largest exact
// integer, 2^53-1 = 9007199254740991) is unknown with a reason, never a wrapped or rounded number.
//
// spec: harness / Per-run token counts on the board
func TestTokensUnrepresentableTotals(t *testing.T) {
	const maxSafe = "9007199254740991"
	claudeUsage := func(slot, v string) string {
		u := map[string]string{"input_tokens": "0", "cache_creation_input_tokens": "0", "cache_read_input_tokens": "0", "output_tokens": "0"}
		u[slot] = v
		return fmt.Sprintf(`{"input_tokens":%s,"cache_creation_input_tokens":%s,"cache_read_input_tokens":%s,"output_tokens":%s}`, u["input_tokens"], u["cache_creation_input_tokens"], u["cache_read_input_tokens"], u["output_tokens"])
	}
	codexUsage := func(slot, v string) string {
		u := map[string]string{"input_tokens": "0", "cached_input_tokens": "0", "output_tokens": "0"}
		u[slot] = v
		return fmt.Sprintf(`{"input_tokens":%s,"cached_input_tokens":%s,"output_tokens":%s}`, u["input_tokens"], u["cached_input_tokens"], u["output_tokens"])
	}
	type tc struct {
		host, slot string
		values     []string
		ok         bool
	}
	var cases []tc
	for _, slot := range []string{"input_tokens", "cache_creation_input_tokens", "cache_read_input_tokens", "output_tokens"} {
		cases = append(cases,
			tc{"claude", slot, []string{"9223372036854775807", "9223372036854775807", "3"}, false}, // wraps to 1 in int64
			tc{"claude", slot, []string{"9007199254740990", "1"}, true},                            // exactly 2^53-1
			tc{"claude", slot, []string{"9007199254740990", "2"}, false},
			tc{"claude", slot, []string{"9007199254740993"}, false}) // one count JSON.parse would round
	}
	for _, slot := range []string{"input_tokens", "cached_input_tokens", "output_tokens"} {
		cases = append(cases,
			tc{"codex", slot, []string{"9223372036854775807", "9223372036854775807", "3"}, false},
			tc{"codex", slot, []string{"9007199254740990", "1"}, true},
			tc{"codex", slot, []string{"9007199254740990", "2"}, false})
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s %s %v", c.host, c.slot, c.values), func(t *testing.T) {
			projects, sessions := tokenHome(t)
			for i, v := range c.values {
				if c.host == "claude" {
					writeFile(t, filepath.Join(projects, "-w", fmt.Sprintf("s%d.jsonl", i)), claudeLine(fmt.Sprintf("m%d", i), "s", "/w", "2026-12-09T10:00:00Z", claudeUsage(c.slot, v))+"\n")
				} else {
					writeFile(t, filepath.Join(sessions, fmt.Sprintf("rollout-%d.jsonl", i)), codexMeta("/w")+"\n"+codexTotal("2026-12-09T10:00:00Z", codexUsage(c.slot, v))+"\n")
				}
			}
			h := hostOf(t, readTokens(t), "/w", c.host)
			if c.ok {
				if h.Status != StatusOK || !strings.Contains(counts(h), maxSafe) {
					t.Fatalf("%+v (%s), want ok with %s", h, counts(h), maxSafe)
				}
				return
			}
			if h.Status != StatusUnknown || !strings.Contains(h.Reason, c.slot) || !strings.Contains(h.Reason, "larger than "+maxSafe) || counts(h) != "nil/nil/nil/nil/nil" {
				t.Fatalf("%+v (%s), want unknown naming %s as larger than %s", h, counts(h), c.slot, maxSafe)
			}
		})
	}
}

// The remaining paths of review R1's invariant: a folder or file that cannot be read, and a count past int64, hide
// evidence that could belong to any worktree, so the host is unknown everywhere rather than a smaller total.
//
// spec: harness / Per-run token counts on the board
func TestTokensUnreadableSourcesAndHugeCount(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads unreadable files")
	}
	allUnknown := func(t *testing.T, host, reason string) {
		t.Helper()
		rep := readTokens(t)
		for _, w := range testWorktrees {
			if h := hostOf(t, rep, w, host); h.Status != StatusUnknown || !strings.Contains(h.Reason, reason) || counts(h) != "nil/nil/nil/nil/nil" {
				t.Fatalf("%s %s = %+v, want unknown containing %q", w, host, h, reason)
			}
		}
	}
	good := claudeLine("m1", "s", "/w/.worktrees/ab", "2026-12-09T10:00:00Z", `{"input_tokens":1,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":0}`)
	t.Run("projects folder unreadable", func(t *testing.T) {
		projects, _ := tokenHome(t)
		writeFile(t, filepath.Join(projects, "-w", "s.jsonl"), good+"\n")
		if err := os.Chmod(projects, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(projects, 0o755) })
		allUnknown(t, "claude", "cannot read Claude Code projects folder")
	})
	t.Run("codex rollout unreadable", func(t *testing.T) {
		_, sessions := tokenHome(t)
		writeFile(t, filepath.Join(sessions, "rollout-ok.jsonl"), codexMeta("/w/.worktrees/ab")+"\n"+codexTotal("2026-12-09T10:00:00Z", `{"input_tokens":1,"cached_input_tokens":0,"output_tokens":0}`)+"\n")
		bad := filepath.Join(sessions, "rollout-bad.jsonl")
		writeFile(t, bad, codexMeta("/w")+"\n")
		if err := os.Chmod(bad, 0); err != nil {
			t.Fatal(err)
		}
		allUnknown(t, "codex", "cannot read Codex log rollout-bad.jsonl")
	})
	t.Run("codex sessions folder unreadable", func(t *testing.T) {
		_, sessions := tokenHome(t)
		writeFile(t, filepath.Join(sessions, "2026", "rollout-ok.jsonl"), codexMeta("/w")+"\n")
		if err := os.Chmod(filepath.Join(sessions, "2026"), 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(sessions, "2026"), 0o755) })
		allUnknown(t, "codex", "cannot read Codex session logs")
	})
	t.Run("count past int64", func(t *testing.T) {
		projects, _ := tokenHome(t)
		writeFile(t, filepath.Join(projects, "-w", "s.jsonl"), good+"\n"+claudeLine("m2", "s", "/w/.worktrees/ab", "2026-12-09T10:00:00Z", `{"input_tokens":9223372036854775808}`)+"\n")
		rep := readTokens(t)
		if h := hostOf(t, rep, "/w/.worktrees/ab", "claude"); h.Status != StatusUnknown || !strings.Contains(h.Reason, "input_tokens is not a nonnegative integer: 9223372036854775808") {
			t.Fatalf("ab claude = %+v", h)
		}
	})
}

// Review round 2 on PR #762 (R1, Codex path): token accounting classifies every event by its decoded payload type,
// not by whether the raw line spells "token_count", so an event whose discriminant is unreadable is damage and an
// escaped spelling still counts.
//
// spec: harness / Per-run token counts on the board
func TestTokensCodexPayloadType(t *testing.T) {
	header := codexMeta("/w")
	total := codexTotal("2026-12-09T10:00:00Z", `{"input_tokens":1,"cached_input_tokens":0,"output_tokens":0}`)
	event := func(payloadType string) string {
		return `{"timestamp":"2026-12-09T10:01:00Z","type":"event_msg","payload":{` + payloadType + `"info":{"total_token_usage":{"input_tokens":5,"cached_input_tokens":0,"output_tokens":0}}}}`
	}
	cases := []struct {
		name, line, want string
	}{
		{"absent payload type", event(``), "unknown: Codex event without a payload type"},
		{"null payload type", event(`"type":null,`), "unknown: Codex event without a payload type"},
		{"numeric payload type", event(`"type":7,`), "unknown: Codex event without a payload type"},
		{"empty payload type beside the marker text", event(`"type":"","note":"token_count",`), "unknown: Codex event without a payload type"},
		{"payload not an object", `{"timestamp":"2026-12-09T10:01:00Z","type":"event_msg","payload":"token_count"}`, "unknown: Codex event without a readable payload"},
		{"escaped token_count is a total", event(`"type":"token\u005fcount",`), "5/nil/nil/0/0"},
		{"ordinary non-token event", `{"timestamp":"2026-12-09T10:01:00Z","type":"event_msg","payload":{"type":"agent_message","message":"input_tokens 5"}}`, "1/nil/nil/0/0"},
		{"other record type", `{"timestamp":"2026-12-09T10:01:00Z","type":"response_item","payload":{"type":"message"}}`, "1/nil/nil/0/0"},
		{"token_count without a total", `{"timestamp":"2026-12-09T10:01:00Z","type":"event_msg","payload":{"type":"token_count","info":null,"rate_limits":null}}`, "1/nil/nil/0/0"},
		{"record whose payload has no type", `{"timestamp":"2026-12-09T10:01:00Z","type":"turn_context","payload":{"cwd":"/w"}}`, "1/nil/nil/0/0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, sessions := tokenHome(t)
			// The unterminated tail, an event with a null payload type, is still being written and stays exempt.
			writeFile(t, filepath.Join(sessions, "rollout-s.jsonl"), header+"\n"+total+"\n"+tc.line+"\n"+event(`"type":null,`))
			h := hostOf(t, readTokens(t), "/w", "codex")
			if reason, unknownWant := strings.CutPrefix(tc.want, "unknown: "); unknownWant {
				if h.Status != StatusUnknown || !strings.Contains(h.Reason, reason) || counts(h) != "nil/nil/nil/nil/nil" {
					t.Fatalf("codex = %+v (%s), want unknown containing %q", h, counts(h), reason)
				}
			} else if h.Status != StatusOK || counts(h) != tc.want {
				t.Fatalf("codex = %+v (%s), want ok %s", h, counts(h), tc.want)
			}
		})
	}
}
