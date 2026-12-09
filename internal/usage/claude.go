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
	"syscall"
	"time"
)

// claudeWindows are the rate_limits windows Claude Code's status line payload can carry, in report order.
var claudeWindows = []string{"five_hour", "seven_day", "spend_limit"}

const (
	payloadCap    = 1 << 20            // bytes of stdin buffered for the cache; a larger payload is passed through only
	sessionMaxAge = 7 * 24 * time.Hour // a session snapshot older than this is pruned on write
)

// cacheLockWait bounds the wait for the cache lock; past it the update is skipped (design D4). A var so a test can
// lengthen it to prove serialization.
var cacheLockWait = 100 * time.Millisecond

// betweenCacheReadAndWrite is a test seam, nil in production: called under the lock after the cache is read and
// before it is written, so a test can force writers to interleave.
var betweenCacheReadAndWrite func()

// cachedWindow is one kept rate_limits window. SeenAt is when this exact figure was first seen.
type cachedWindow struct {
	UsedPercentage float64   `json:"used_percentage"`
	ResetsAt       int64     `json:"resets_at"`
	SeenAt         time.Time `json:"seen_at"`
}

// sessionSnapshot is a session's latest current-context snapshot as Claude Code reported it (design D6): the
// context_window object verbatim, nulls included, never cumulative session consumption.
type sessionSnapshot struct {
	CWD           string          `json:"cwd,omitempty"`
	ContextWindow json.RawMessage `json:"context_window,omitempty"`
	SeenAt        time.Time       `json:"seen_at"`
}

type claudeCache struct {
	Windows  map[string]cachedWindow    `json:"windows,omitempty"`
	Sessions map[string]sessionSnapshot `json:"sessions,omitempty"`
}

func claudeCachePath() string { return filepath.Join(cacheDir(), "claude-statusline.json") }

// statusPayload is the part of Claude Code's status line stdin ateam reads.
type statusPayload struct {
	SessionID     string                     `json:"session_id"`
	CWD           string                     `json:"cwd"`
	RateLimits    map[string]json.RawMessage `json:"rate_limits"`
	ContextWindow json.RawMessage            `json:"context_window"`
}

// payloadWindow validates one rate_limits window: used_percentage finite and >= 0 (above 100 kept, as for Codex),
// resets_at a positive integer whose time encodes. A malformed window is skipped; others still count.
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

// storedWindow validates one persisted window with the payload rules plus a present, non-zero, encodable seen_at.
// The reader trusts nothing the writer validated: the file is a source like any other (review R2 on PR #753).
func storedWindow(raw json.RawMessage) (cachedWindow, bool) {
	w, ok := payloadWindow(raw)
	if !ok {
		return cachedWindow{}, false
	}
	var s struct {
		SeenAt *time.Time `json:"seen_at"`
	}
	if json.Unmarshal(raw, &s) != nil || s.SeenAt == nil || s.SeenAt.IsZero() || encodable(*s.SeenAt) != nil {
		return cachedWindow{}, false
	}
	w.SeenAt = *s.SeenAt
	return w, true
}

// parseCache decodes the cache file whole or not at all, keeping each known window that passes storedWindow and
// naming the ones that do not.
func parseCache(data []byte) (c claudeCache, invalid []string, err error) {
	var raw struct {
		Windows  map[string]json.RawMessage `json:"windows"`
		Sessions map[string]sessionSnapshot `json:"sessions"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return claudeCache{}, nil, err
	}
	c.Sessions = raw.Sessions
	for _, name := range claudeWindows {
		r, ok := raw.Windows[name]
		if !ok {
			continue
		}
		w, ok := storedWindow(r)
		if !ok {
			invalid = append(invalid, name)
			continue
		}
		if c.Windows == nil {
			c.Windows = map[string]cachedWindow{}
		}
		c.Windows[name] = w
	}
	return c, invalid, nil
}

// mergePayload joins one payload into c at time now (design D4). Per window the kept figure is the greater by
// resets_at, then used_percentage; an equal figure keeps the earlier SeenAt. The join does not depend on the order
// payloads arrive in, so an idle session repeating an old figure changes nothing.
func mergePayload(c *claudeCache, p statusPayload, now time.Time) {
	for _, name := range claudeWindows {
		raw, ok := p.RateLimits[name]
		if !ok {
			continue
		}
		w, ok := payloadWindow(raw)
		if !ok {
			continue
		}
		w.SeenAt = now
		if c.Windows == nil {
			c.Windows = map[string]cachedWindow{}
		}
		kept, had := c.Windows[name]
		switch {
		case !had, w.ResetsAt > kept.ResetsAt, w.ResetsAt == kept.ResetsAt && w.UsedPercentage > kept.UsedPercentage:
			c.Windows[name] = w
		case w.ResetsAt == kept.ResetsAt && w.UsedPercentage == kept.UsedPercentage && now.Before(kept.SeenAt):
			kept.SeenAt = now
			c.Windows[name] = kept
		}
	}
	if p.SessionID != "" {
		if c.Sessions == nil {
			c.Sessions = map[string]sessionSnapshot{}
		}
		if kept, had := c.Sessions[p.SessionID]; !had || !now.Before(kept.SeenAt) {
			c.Sessions[p.SessionID] = sessionSnapshot{CWD: p.CWD, ContextWindow: p.ContextWindow, SeenAt: now}
		}
	}
	for id, s := range c.Sessions {
		if now.Sub(s.SeenAt) > sessionMaxAge {
			delete(c.Sessions, id)
		}
	}
}

// cachePayload merges one status line payload into the cache file under the cache lock, replacing the file
// atomically. It returns an error, and changes nothing, when the payload is not JSON or the lock is not obtained
// within cacheLockWait.
func cachePayload(payload []byte, now time.Time) error {
	var p statusPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("status line payload: %w", err)
	}
	path := claudeCachePath()
	unlock, err := lockFile(path+".lock", cacheLockWait)
	if err != nil {
		return err
	}
	defer unlock()
	var c claudeCache
	if data, err := os.ReadFile(path); err == nil {
		// A corrupt cache is replaced, never partly merged, and an invalid window in it is dropped: the cache holds
		// only readings the next payloads restore (review R2 on PR #753).
		c, _, _ = parseCache(data)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if betweenCacheReadAndWrite != nil {
		betweenCacheReadAndWrite()
	}
	mergePayload(&c, p, now)
	out, err := json.Marshal(c)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".claude-statusline-*.json")
	if err != nil {
		return err
	}
	_, werr := f.Write(out)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(f.Name(), path)
	}
	if werr != nil {
		_ = os.Remove(f.Name())
	}
	return werr
}

// readClaude reports the cached status line reading at now: unknown without a cache, with an unreadable one, or
// with no unexpired window; otherwise ok with read_at the oldest first-seen time among the windows shown.
func readClaude(now time.Time) Host {
	const source, stability = "Claude Code status line", "documented"
	data, err := os.ReadFile(claudeCachePath())
	if errors.Is(err, fs.ErrNotExist) {
		return unknown("claude", source, stability, "no reading yet; run ateam statusline install (API-key sessions send none)")
	}
	if err != nil {
		return unknown("claude", source, stability, "status line cache unreadable: "+err.Error())
	}
	c, invalid, err := parseCache(data)
	if err != nil {
		return unknown("claude", source, stability, "status line cache unparseable: "+err.Error())
	}
	if len(invalid) > 0 {
		return unknown("claude", source, stability, "status line cache holds an invalid window: "+strings.Join(invalid, ", "))
	}
	h := Host{Host: "claude", Status: StatusOK, Source: source, Stability: stability}
	for _, name := range claudeWindows {
		w, ok := c.Windows[name]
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
		return unknown("claude", source, stability, "no current window in the status line cache")
	}
	return h
}

// capWriter keeps the first payloadCap bytes written to it and notes whether more arrived.
type capWriter struct {
	buf  bytes.Buffer
	over bool
}

func (w *capWriter) Write(p []byte) (int, error) {
	if room := payloadCap - w.buf.Len(); room > 0 {
		if len(p) <= room {
			w.buf.Write(p)
		} else {
			w.buf.Write(p[:room])
			w.over = true
		}
	} else if len(p) > 0 {
		w.over = true
	}
	return len(p), nil
}

// RunStatusLine is `ateam statusline run --state <enc>` (design D5). It runs the user's command exactly as Claude Code
// does, `/bin/sh -c <command>` in this process's group (so Claude Code's SIGTERM to the group reaches it), with the
// exact stdin bytes and inherited stdout and stderr, and returns its exit status. When the command dies by a signal,
// kill is called with that signal so the caller can re-raise it. Caching runs alongside, bounded by the cache lock
// wait, and never changes output or status. With no user command it prints nothing and returns 0.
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
	captured := &capWriter{}
	if cmdText == "" {
		_, _ = io.Copy(captured, stdin)
		cacheIfComplete(captured, now)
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
	cached := make(chan struct{})
	go func() {
		defer close(cached)
		// A command that exits without reading makes the pipe write fail with EPIPE (an error, not a signal, on a
		// descriptor other than 1 or 2); the rest of stdin is still read so the reading is cached.
		if _, err := io.Copy(pipe, io.TeeReader(stdin, captured)); err != nil {
			_, _ = io.Copy(captured, stdin)
		}
		_ = pipe.Close()
		cacheIfComplete(captured, now)
	}()
	werr := cmd.Wait()
	<-cached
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

// cacheIfComplete caches the captured payload unless it exceeded the cap; every failure is silent (design D5).
func cacheIfComplete(c *capWriter, now func() time.Time) {
	if c.over {
		return
	}
	_ = cachePayload(c.buf.Bytes(), now())
}
