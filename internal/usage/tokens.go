package usage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// notImplemented is the reason every worktree's Antigravity and Gemini CLI tokens are unknown (#745 D4).
const notImplemented = "per-run token source not implemented"

// TokenHost is one host's token counts for one worktree: ok with the counts the host recorded, the number of
// sessions and the newest reading time, or unknown with a reason and no figure. A nil count was not recorded; a
// recorded 0 is kept as 0 (D6). Claude Code fills input, cache write, cache read and output; Codex fills input,
// cached input (part of input, as Codex counts it) and output.
type TokenHost struct {
	Host                     string     `json:"host"`
	Status                   string     `json:"status"`
	Reason                   string     `json:"reason,omitempty"`
	Source                   string     `json:"source"`
	Stability                string     `json:"stability,omitempty"`
	ReadAt                   *time.Time `json:"read_at,omitempty"`
	Sessions                 int        `json:"sessions,omitempty"`
	InputTokens              *int64     `json:"input_tokens,omitempty"`
	CacheCreationInputTokens *int64     `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     *int64     `json:"cache_read_input_tokens,omitempty"`
	CachedInputTokens        *int64     `json:"cached_input_tokens,omitempty"`
	OutputTokens             *int64     `json:"output_tokens,omitempty"`
}

// WorktreeTokens lists every host, in the fixed order claude, codex, antigravity, gemini, for one worktree.
type WorktreeTokens struct {
	Path  string      `json:"path"`
	Hosts []TokenHost `json:"hosts"`
}

// TokenReport is one entry per requested worktree, in the order requested.
type TokenReport struct {
	Worktrees []WorktreeTokens `json:"worktrees"`
}

// tokenDamage is a record that could not be read. cwd is the folder it belongs to; "" means it cannot be placed and
// could belong to any worktree (D6).
type tokenDamage struct {
	cwd    string
	reason string
}

// parseCount reads one token count: absent or null is not recorded (nil); otherwise an integer >= 0.
func parseCount(raw json.RawMessage) (*int64, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	v, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil || v < 0 {
		return nil, fmt.Errorf("is not a nonnegative integer: %s", raw)
	}
	return &v, nil
}

// parseReadingTime reads an RFC 3339 timestamp that the report can encode.
func parseReadingTime(ts string) (time.Time, error) {
	at, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, errors.New("an unreadable timestamp")
	}
	if err := encodable(at); err != nil {
		return time.Time{}, errors.New("a timestamp that cannot be reported")
	}
	return at.UTC(), nil
}

// fileMemo keeps each file's scan while its size and modification time are unchanged, so a read rescans only files
// that changed (D5): about 500 MB of logs would otherwise be decoded every minute the board is open. Entries unused
// for memoKeep are dropped, so deleted files do not stay in memory.
type fileMemo[T any] struct {
	mu    sync.Mutex
	m     map[string]memoEntry[T]
	swept time.Time
}

type memoEntry[T any] struct {
	size    int64
	mod     time.Time
	used    time.Time
	scanned T
}

const memoKeep = 10 * time.Minute

// get returns path's scan, from the memo when the file's size and modification time are unchanged; a file
// rewritten to the same size within the file system's time resolution would be missed, which the hosts' append-only
// logs never do. A file that cannot be stat'ed is scanned (the
// scan reports why it cannot be read) and not kept.
func (m *fileMemo[T]) get(path string, now time.Time, scan func() T) T {
	info, err := os.Stat(path)
	if err != nil {
		return scan()
	}
	m.mu.Lock()
	m.sweep(now)
	e, ok := m.m[path]
	if ok && e.size == info.Size() && e.mod.Equal(info.ModTime()) {
		e.used = now
		m.m[path] = e
		m.mu.Unlock()
		return e.scanned
	}
	m.mu.Unlock()
	v := scan()
	m.mu.Lock()
	if m.m == nil {
		m.m = map[string]memoEntry[T]{}
	}
	m.m[path] = memoEntry[T]{size: info.Size(), mod: info.ModTime(), used: now, scanned: v}
	m.mu.Unlock()
	return v
}

// sweep drops entries unused past memoKeep, at most once per memoKeep. The caller holds mu.
func (m *fileMemo[T]) sweep(now time.Time) {
	if now.Sub(m.swept) < memoKeep {
		return
	}
	m.swept = now
	for p, e := range m.m {
		if now.Sub(e.used) > memoKeep {
			delete(m.m, p)
		}
	}
}

// tokenSources is every file's scan one token read used, before matching to worktrees.
type tokenSources struct {
	claude      []claudeFile
	claudeFault string // a fault that hides every Claude Code file
	codex       []codexSession
	codexFault  string
}

type codexSession struct {
	rel string
	codexFile
}

// Tokens reports per-run token counts for each worktree path (#745), from a read reused for cacheTTL while the same
// paths are asked for.
func (r *Reader) Tokens(ctx context.Context, paths []string) TokenReport {
	clean := make([]string, len(paths))
	for i, p := range paths {
		clean[i] = filepath.Clean(p)
	}
	key := strings.Join(clean, "\x00")
	r.tokMu.Lock()
	defer r.tokMu.Unlock()
	if r.tokHave && r.tokKey == key && r.now().Sub(r.tokAt) < cacheTTL {
		return r.tokCached
	}
	rep := buildTokenReport(clean, r.readTokenSources(ctx, clean))
	r.tokCached, r.tokKey, r.tokAt, r.tokHave = rep, key, r.now(), true
	return rep
}

func (r *Reader) readTokenSources(ctx context.Context, worktrees []string) tokenSources {
	var src tokenSources
	now := r.now()
	if projects, err := claudeProjectsDir(); err != nil {
		src.claudeFault = err.Error()
	} else if rels, err := listTranscripts(projects, worktrees); err != nil {
		src.claudeFault = err.Error()
	} else {
		for _, rel := range rels {
			if ctx.Err() != nil {
				src.claudeFault = "token read cancelled"
				break
			}
			path := filepath.Join(projects, filepath.FromSlash(rel))
			src.claude = append(src.claude, r.claudeMemo.get(path, now, func() claudeFile { return scanTranscript(projects, rel) }))
		}
	}
	sessions, err := codexSessionsDir()
	if err != nil {
		src.codexFault = err.Error()
		return src
	}
	if _, err := os.Stat(sessions); errors.Is(err, fs.ErrNotExist) {
		return src // no Codex sessions at all
	}
	rels, err := listRollouts(sessions)
	if err != nil {
		src.codexFault = err.Error()
		return src
	}
	for _, rel := range rels {
		if ctx.Err() != nil {
			src.codexFault = "token read cancelled"
			break
		}
		src.codex = append(src.codex, codexSession{rel: rel, codexFile: r.scanCodex(sessions, rel)})
	}
	return src
}

// scanCodex is scanCodexFile through the memo the usage read shares (D2).
func (r *Reader) scanCodex(sessions, rel string) codexFile {
	path := filepath.Join(sessions, filepath.FromSlash(rel))
	return r.codexMemo.get(path, r.now(), func() codexFile { return scanCodexFile(sessions, rel) })
}

// owner is the index of the longest worktree path containing dir by whole path components, or -1 (D3).
func owner(worktrees []string, dir string) int {
	best := -1
	for i, w := range worktrees {
		if dir == w || strings.HasPrefix(dir, strings.TrimSuffix(w, string(filepath.Separator))+string(filepath.Separator)) {
			if best < 0 || len(w) > len(worktrees[best]) {
				best = i
			}
		}
	}
	return best
}

// tally adds one host's records for one worktree. Each count stays known only while every record recorded it and
// its total stays exact.
type tally struct {
	sessions map[string]bool
	newest   time.Time
	sums     [5]int64 // input, cache write, cache read, cached input, output
	missing  [5]bool
	tooLarge [5]bool
	damage   []string
}

// maxExact is the largest total reported, 2^53-1: the board reads counts as JavaScript numbers, which hold no larger
// integer exactly, and checking before each addition also keeps int64 from wrapping (review R2 on PR #762).
const maxExact = 1<<53 - 1

var countNames = [5]string{"input_tokens", "cache_creation_input_tokens", "cache_read_input_tokens", "cached_input_tokens", "output_tokens"}

func (t *tally) add(session string, at time.Time, counts [5]*int64, used [5]bool) {
	if t.sessions == nil {
		t.sessions = map[string]bool{}
	}
	t.sessions[session] = true
	if at.After(t.newest) {
		t.newest = at
	}
	for i, c := range counts {
		if !used[i] {
			continue
		}
		switch {
		case c == nil:
			t.missing[i] = true
		case *c > maxExact-t.sums[i]:
			t.tooLarge[i] = true
		default:
			t.sums[i] += *c
		}
	}
}

var (
	claudeFields = [5]bool{true, true, true, false, true}
	codexFields  = [5]bool{true, false, false, true, true}
)

// place charges damage to the worktree owning its folder, or to every worktree when it cannot be placed (D6).
func place(tallies []tally, worktrees []string, d tokenDamage) {
	if d.cwd == "" {
		for i := range tallies {
			tallies[i].damage = append(tallies[i].damage, d.reason)
		}
		return
	}
	if i := owner(worktrees, d.cwd); i >= 0 {
		tallies[i].damage = append(tallies[i].damage, d.reason)
	}
}

func buildTokenReport(worktrees []string, src tokenSources) TokenReport {
	claude := make([]tally, len(worktrees))
	codex := make([]tally, len(worktrees))
	if src.claudeFault != "" {
		place(claude, worktrees, tokenDamage{reason: src.claudeFault})
	}
	if src.codexFault != "" {
		place(codex, worktrees, tokenDamage{reason: src.codexFault})
	}

	// One response can appear in more than one file; it counts once, from its latest line (D1).
	latest := map[string]claudeRecord{}
	for _, f := range src.claude {
		for _, d := range f.damage {
			place(claude, worktrees, d)
		}
		for _, rec := range f.records {
			if old, ok := latest[rec.id]; !ok || rec.after(old) {
				latest[rec.id] = rec
			}
		}
	}
	for _, rec := range latest {
		if i := owner(worktrees, rec.cwd); i >= 0 {
			claude[i].add(rec.session, rec.at, [5]*int64{rec.input, rec.cacheWrite, rec.cacheRead, nil, rec.output}, claudeFields)
		}
	}

	for _, s := range src.codex {
		for _, d := range s.damage {
			place(codex, worktrees, d)
		}
		if s.totals == nil || s.cwd == "" {
			continue
		}
		if i := owner(worktrees, s.cwd); i >= 0 {
			t := s.totals
			codex[i].add(s.rel, t.at, [5]*int64{t.input, nil, nil, t.cachedInput, t.output}, codexFields)
		}
	}

	out := TokenReport{Worktrees: make([]WorktreeTokens, len(worktrees))}
	for i, w := range worktrees {
		out.Worktrees[i] = WorktreeTokens{Path: w, Hosts: []TokenHost{
			claude[i].host("claude", transcriptSource, transcriptStability, "no Claude Code session found in this worktree"),
			codex[i].host("codex", codexSource, codexStability, "no Codex session found in this worktree"),
			{Host: "antigravity", Status: StatusUnknown, Reason: notImplemented, Source: "Antigravity CLI"},
			{Host: "gemini", Status: StatusUnknown, Reason: notImplemented, Source: "Gemini CLI"},
		}}
	}
	return out
}

func (t tally) host(name, source, stability, none string) TokenHost {
	h := TokenHost{Host: name, Status: StatusUnknown, Source: source, Stability: stability}
	if len(t.damage) > 0 {
		sort.Strings(t.damage)
		h.Reason = t.damage[0]
		if n := len(t.damage) - 1; n > 0 {
			h.Reason += fmt.Sprintf(" (and %d more)", n)
		}
		return h
	}
	if len(t.sessions) == 0 {
		h.Reason = none
		return h
	}
	used := claudeFields
	if name == "codex" {
		used = codexFields
	}
	for i, big := range t.tooLarge {
		if used[i] && big {
			h.Reason = fmt.Sprintf("%s total is larger than %d, the largest count the board can show exactly", countNames[i], maxExact)
			return h
		}
	}
	h.Status = StatusOK
	h.Sessions = len(t.sessions)
	at := t.newest
	h.ReadAt = &at
	fields := [5]**int64{&h.InputTokens, &h.CacheCreationInputTokens, &h.CacheReadInputTokens, &h.CachedInputTokens, &h.OutputTokens}
	for i, dst := range fields {
		if used[i] && !t.missing[i] {
			v := t.sums[i]
			*dst = &v
		}
	}
	return h
}
