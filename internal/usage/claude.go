package usage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// claudeWindows are the rate_limits windows Claude Code's status line payload can carry, in report order.
var claudeWindows = []string{"five_hour", "seven_day", "spend_limit"}

const (
	payloadCap = 1 << 20 // bytes of stdin decoded for the log; a larger payload is passed through only
	logDays    = 8       // the reader joins today's log file and the seven before it, and deletes older ones
)

// appendWait bounds how long run waits, once the user's command has exited, for the reading to be appended; past it
// the reading is dropped (design D5). A var so a test can widen it on a slow machine.
var appendWait = 20 * time.Millisecond

// appending counts logPayload goroutines still running, including ones run stopped waiting for, so a test can fail
// when one outlives it (#765).
var appending sync.WaitGroup

// beforeAppend is a test seam, nil in production: called after the payload is decoded and before it is appended.
var beforeAppend func()

// cachedWindow is one kept rate_limits window. SeenAt is when this exact figure was first seen.
type cachedWindow struct {
	UsedPercentage float64
	ResetsAt       int64
	SeenAt         time.Time
}

// logPath is the day's status line log in dir (design D4): one file per UTC date.
func logPath(dir string, day time.Time) string {
	return filepath.Join(dir, "claude-statusline-"+day.UTC().Format(time.DateOnly)+".jsonl")
}

// payloadWindow validates one rate_limits window: used_percentage finite and >= 0 (above 100 kept, as for Codex),
// resets_at a positive integer whose time encodes.
func payloadWindow(raw json.RawMessage) (cachedWindow, bool) {
	var w struct {
		UsedPercentage *float64     `json:"used_percentage"`
		ResetsAt       *json.Number `json:"resets_at"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&w); err != nil || w.UsedPercentage == nil || w.ResetsAt == nil {
		return cachedWindow{}, false
	}
	u := *w.UsedPercentage
	r, err := w.ResetsAt.Int64()
	if err != nil || math.IsNaN(u) || math.IsInf(u, 0) || u < 0 || r <= 0 || encodable(time.Unix(r, 0)) != nil {
		return cachedWindow{}, false
	}
	return cachedWindow{UsedPercentage: u, ResetsAt: r}, true
}

// logLine is the line one payload appends (design D4): seen_at plus the payload's session_id, cwd, rate_limits and
// context_window as given, absent members left out and nulls kept. ok is false when the payload is not a JSON object.
func logLine(payload map[string]json.RawMessage, now time.Time) (line []byte, ok bool) {
	if payload == nil {
		return nil, false
	}
	rec := map[string]json.RawMessage{}
	for _, k := range []string{"session_id", "cwd", "rate_limits", "context_window"} {
		if v, has := payload[k]; has {
			rec[k] = v
		}
	}
	seen, err := json.Marshal(now.UTC())
	if err != nil {
		return nil, false
	}
	rec["seen_at"] = seen
	line, err = json.Marshal(rec) // compacts each member, so the line holds no newline
	if err != nil {
		return nil, false
	}
	return append(line, '\n'), true
}

// appendLine adds line to the day's log with one O_APPEND write. There is no read, lock or temporary file, so the
// writer never waits on another session; an interrupted write leaves at most a partial line, which the reader skips.
func appendLine(line []byte, dir string, now time.Time) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(logPath(dir, now), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.Write(line)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	return werr
}

// lineWindows validates one log line: a JSON object with a present, non-zero, encodable seen_at, and every known
// window it carries valid. The reader trusts nothing a writer validated (review R2 on PR #753): an invalid line is
// skipped whole, never read as 0.
func lineWindows(line []byte) (map[string]cachedWindow, bool) {
	var rec struct {
		SeenAt     *time.Time                 `json:"seen_at"`
		RateLimits map[string]json.RawMessage `json:"rate_limits"`
	}
	if json.Unmarshal(line, &rec) != nil || rec.SeenAt == nil || rec.SeenAt.IsZero() || encodable(*rec.SeenAt) != nil {
		return nil, false
	}
	ws := map[string]cachedWindow{}
	for _, name := range claudeWindows {
		raw, has := rec.RateLimits[name]
		if !has {
			continue
		}
		w, ok := payloadWindow(raw)
		if !ok {
			return nil, false
		}
		w.SeenAt = *rec.SeenAt
		ws[name] = w
	}
	return ws, true
}

// join folds w into kept (design D4): the greater by resets_at, then used_percentage, wins; an equal figure keeps
// the earlier SeenAt. The result does not depend on the order lines are read in.
func join(kept map[string]cachedWindow, name string, w cachedWindow) {
	k, had := kept[name]
	switch {
	case !had, w.ResetsAt > k.ResetsAt, w.ResetsAt == k.ResetsAt && w.UsedPercentage > k.UsedPercentage:
		kept[name] = w
	case w.ResetsAt == k.ResetsAt && w.UsedPercentage == k.UsedPercentage && w.SeenAt.Before(k.SeenAt):
		kept[name] = w
	}
}

// readLog joins the valid lines of the logDays most recent daily files at now and deletes files dated before them.
// lines counts the valid lines read.
func readLog(now time.Time) (kept map[string]cachedWindow, lines int, err error) {
	entries, err := os.ReadDir(cacheDir())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	oldest := now.UTC().AddDate(0, 0, -(logDays - 1)).Format(time.DateOnly)
	kept = map[string]cachedWindow{}
	for _, e := range entries {
		date, isLog := strings.CutPrefix(e.Name(), "claude-statusline-")
		date, isLog2 := strings.CutSuffix(date, ".jsonl")
		if _, perr := time.Parse(time.DateOnly, date); !isLog || !isLog2 || perr != nil {
			continue
		}
		path := filepath.Join(cacheDir(), e.Name())
		if date < oldest {
			_ = os.Remove(path)
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, 0, err
		}
		for _, line := range bytes.Split(data, []byte("\n")) {
			ws, ok := lineWindows(line)
			if !ok {
				continue
			}
			lines++
			for name, w := range ws {
				join(kept, name, w)
			}
		}
	}
	return kept, lines, nil
}

// readClaude reports the logged status line reading at now: unknown with no valid line, an unreadable log, or no
// unexpired window; otherwise ok with read_at the oldest first-seen time among the windows shown.
func readClaude(now time.Time) Host {
	const source, stability = "Claude Code status line", "documented"
	kept, lines, err := readLog(now)
	if err != nil {
		return unknown("claude", source, stability, "status line log unreadable: "+err.Error())
	}
	if lines == 0 {
		return unknown("claude", source, stability, "no reading yet; run ateam statusline install (API-key sessions send none)")
	}
	h := Host{Host: "claude", Status: StatusOK, Source: source, Stability: stability}
	for _, name := range claudeWindows {
		w, ok := kept[name]
		if !ok || !now.Before(time.Unix(w.ResetsAt, 0)) {
			continue
		}
		used, resets, seen := w.UsedPercentage, time.Unix(w.ResetsAt, 0).UTC(), w.SeenAt.UTC()
		h.Windows = append(h.Windows, Window{Window: name, UsedPercent: &used, ResetsAt: &resets})
		if h.ReadAt == nil || seen.Before(*h.ReadAt) {
			h.ReadAt = &seen
		}
	}
	if len(h.Windows) == 0 {
		return unknown("claude", source, stability, "no current window in the status line log")
	}
	return h
}

// feed passes the stdin bytes run tees to the decoder until the decoder closes its end; it never fails, so the copy
// to the user's command is never cut short by logging.
type feed struct{ pw *io.PipeWriter }

func (f feed) Write(p []byte) (int, error) {
	_, _ = f.pw.Write(p) // after the decoder is done this fails at once with io.ErrClosedPipe
	return len(p), nil
}

// logPayload decodes one JSON value from r, complete at its closing brace so it never waits for stdin to close, and
// appends its line to the day's log in dir; it reads at most payloadCap bytes, so a larger payload is not logged.
// Failures are silent.
func logPayload(r *io.PipeReader, dir string, now func() time.Time) {
	var p map[string]json.RawMessage
	err := json.NewDecoder(io.LimitReader(r, payloadCap)).Decode(&p)
	_ = r.Close() // the feed stops here: later stdin bytes go only to the command
	if err != nil {
		return
	}
	t := now()
	line, ok := logLine(p, t)
	if !ok {
		return
	}
	if beforeAppend != nil {
		beforeAppend()
	}
	_ = appendLine(line, dir, t)
}

// RunStatusLine is `ateam statusline run --state <enc>` (design D5). It runs the user's command exactly as Claude Code
// does, `/bin/sh -c <command>` in this process's group (so Claude Code's SIGTERM to the group reaches it), with the
// exact stdin bytes and inherited stdout and stderr, and returns its exit status. When the command dies by a signal,
// that signal is returned so the caller can re-raise it. The reading is logged while the command runs; once the
// command has exited, run waits at most appendWait for it and then drops it. With no user command it prints nothing
// and returns 0, waiting at most appendWait from its start.
func RunStatusLine(enc string, stdin io.Reader, stdout, stderr io.Writer, now func() time.Time) (code int, signal syscall.Signal) {
	s, err := decodeState(enc)
	cmdText := ""
	if err == nil {
		cmdText, err = s.command()
	}
	if err != nil {
		// Not a state ateam wrote: there is no user command to run, so show nothing rather than an error line.
		fmt.Fprintf(stderr, "ateam statusline run: %v\n", err)
		return 1, 0
	}
	// The directory is read here, not in the append: an append run abandons may still be writing after the caller's
	// environment has changed, and must not follow a restored HOME into another cache (#765).
	dir := cacheDir()
	pr, pw := io.Pipe()
	tee := feed{pw: pw}
	logged := make(chan struct{})
	appending.Add(1)
	go func() {
		defer appending.Done()
		defer close(logged)
		logPayload(pr, dir, now)
	}()
	if cmdText == "" {
		go func() {
			_, _ = io.Copy(tee, stdin)
			_ = pw.Close()
		}()
		waitLogged(logged)
		return 0, 0
	}

	cmd := exec.Command("/bin/sh", "-c", cmdText)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	pipe, err := cmd.StdinPipe()
	if err != nil {
		fmt.Fprintf(stderr, "ateam statusline run: %v\n", err)
		return 1, 0
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "ateam statusline run: %v\n", err)
		return 127, 0
	}
	go func() {
		// A command that exits without reading makes the pipe write fail with EPIPE (an error, not a signal, on a
		// descriptor other than 1 or 2); the rest of stdin still feeds the decoder.
		if _, err := io.Copy(pipe, io.TeeReader(stdin, tee)); err != nil {
			_, _ = io.Copy(tee, stdin)
		}
		_ = pipe.Close()
		_ = pw.Close()
	}()
	werr := cmd.Wait()
	waitLogged(logged)
	if werr == nil {
		return 0, 0
	}
	var ee *exec.ExitError
	if errors.As(werr, &ee) {
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal()), ws.Signal()
		}
		return ee.ExitCode(), 0
	}
	fmt.Fprintf(stderr, "ateam statusline run: %v\n", werr)
	return 1, 0
}

// waitLogged waits for the reading to be logged, at most appendWait (design D5); past it the reading is dropped.
func waitLogged(logged <-chan struct{}) {
	t := time.NewTimer(appendWait)
	defer t.Stop()
	select {
	case <-logged:
	case <-t.C:
	}
}

// claudeProjectsDir is where Claude Code keeps transcripts: $CLAUDE_CONFIG_DIR/projects, else ~/.claude/projects.
func claudeProjectsDir() (string, error) {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return filepath.Join(d, "projects"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot locate Claude Code projects folder: %w", err)
	}
	return filepath.Join(home, ".claude", "projects"), nil
}
