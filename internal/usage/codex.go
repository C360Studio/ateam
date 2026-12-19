package usage

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	codexSource    = "Codex rollout token_count events"
	codexStability = "observed format"
)

func readCodex() Host {
	sessions, err := codexSessionsDir()
	if err != nil {
		return unknown("codex", codexSource, codexStability, err.Error())
	}
	rels, err := listRollouts(sessions)
	if err != nil {
		return unknown("codex", codexSource, codexStability, err.Error())
	}
	return selectCodex(sessions, rels)
}

// codexSessionsDir is $CODEX_HOME/sessions, or ~/.codex/sessions when CODEX_HOME is unset, as Codex itself resolves it.
func codexSessionsDir() (string, error) {
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("no home directory for Codex logs: %w", err)
		}
		home = filepath.Join(userHome, ".codex")
	}
	return filepath.Join(home, "sessions"), nil
}

// listRollouts returns every rollout-*.jsonl under sessions as a slash-separated relative path.
func listRollouts(sessions string) ([]string, error) {
	if _, err := os.Stat(sessions); errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("no Codex session logs")
	}
	var rels []string
	err := filepath.WalkDir(sessions, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.Type().IsRegular() && strings.HasPrefix(name, "rollout-") && strings.HasSuffix(name, ".jsonl") {
			rel, err := filepath.Rel(sessions, path)
			if err != nil {
				return err
			}
			rels = append(rels, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		// A directory that cannot be read could hold the latest reading (design D2).
		return nil, fmt.Errorf("cannot read Codex session logs: %w", err)
	}
	return rels, nil
}

// codexEvent is the position and raw rate_limits of one token_count event.
type codexEvent struct {
	at     time.Time
	rel    string
	line   int
	limits json.RawMessage
}

// after reports whether e is the later reading under design D2: greater timestamp, then greater relative path, then
// later line, so the choice never depends on the order files are visited in.
func (e codexEvent) after(o codexEvent) bool {
	if !e.at.Equal(o.at) {
		return e.at.After(o.at)
	}
	if e.rel != o.rel {
		return e.rel > o.rel
	}
	return e.line > o.line
}

// codexMtimeMargin is how far a log's modification time may lag its last event: some file systems keep only whole or
// even seconds, so a log can look up to 2 s older than the event just written to it.
const codexMtimeMargin = 2 * time.Second

// selectCodex reports the latest token_count event with non-null rate_limits in the listed files. A file it opens that
// cannot be read, or holds a usage line that cannot be ordered, makes the host unknown, since either could hide the
// latest reading; a malformed latest reading is unknown too, never replaced by an older one.
func selectCodex(sessions string, rels []string) Host {
	return selectCodexFiles(sessions, rels, scanCodexUsage)
}

// selectCodexFiles is selectCodex with the per-file scan replaceable, so tests can count the files opened. Files are
// visited newest-modified first, and the visit ends once no remaining file was modified late enough to hold an event
// after the best one found: a log is append-only, so it holds no event later than its modification time (#805). The
// first file with an event does not end it, because an append of another kind moves a file's time without adding a
// reading.
// shortcut: with no usage event in any log every log is read, about 12 s for 10 GB; read several at once if #813 is taken up.
func selectCodexFiles(sessions string, rels []string, scan func(sessions, rel string) (*codexEvent, error)) Host {
	type rollout struct {
		rel string
		mod time.Time
	}
	files := make([]rollout, len(rels))
	for i, rel := range rels {
		info, err := os.Stat(filepath.Join(sessions, filepath.FromSlash(rel)))
		if err != nil {
			return unknown("codex", codexSource, codexStability, fmt.Sprintf("cannot read Codex log %s: %v", rel, err))
		}
		files[i] = rollout{rel, info.ModTime()}
	}
	slices.SortStableFunc(files, func(a, b rollout) int { return b.mod.Compare(a.mod) })
	var best *codexEvent
	for _, f := range files {
		if best != nil && best.at.Sub(f.mod) > codexMtimeMargin {
			break
		}
		ev, err := scan(sessions, f.rel)
		if err != nil {
			return unknown("codex", codexSource, codexStability, err.Error())
		}
		if ev != nil && (best == nil || ev.after(*best)) {
			best = ev
		}
	}
	if best == nil {
		return unknown("codex", codexSource, codexStability, "no Codex usage events")
	}
	windows, plan, err := parseCodexLimits(best.limits)
	if err != nil {
		return unknown("codex", codexSource, codexStability, fmt.Sprintf("unparseable latest Codex usage event (%s line %d): %v", best.rel, best.line, err))
	}
	at := best.at
	return Host{Host: "codex", Status: StatusOK, Source: codexSource, Stability: codexStability, ReadAt: &at, PlanType: plan, Windows: windows}
}

type codexLine struct {
	Timestamp string `json:"timestamp"`
	Payload   struct {
		Type       string          `json:"type"`
		RateLimits json.RawMessage `json:"rate_limits"`
	} `json:"payload"`
}

var tokenCountMarker = []byte(`"token_count"`)

// codexFile is what the per-run token scan (#745) takes from a rollout: the session's initial folder, its last running
// total and any token damage.
type codexFile struct {
	cwd    string
	totals *codexTotals
	damage []tokenDamage
}

// codexTotals is one token_count event's info.total_token_usage, cumulative for the session; nil counts were not
// recorded.
type codexTotals struct {
	at                         time.Time
	input, cachedInput, output *int64
}

// eachRolloutLine calls visit with every complete line of one rollout and its number, until visit fails. Lines are read
// without a length limit (tool output lines exceed 64 KiB). Codex appends while we read, so a final line without its
// newline may be half written and is not visited.
func eachRolloutLine(sessions, rel string, visit func(line []byte, n int) error) error {
	f, err := os.Open(filepath.Join(sessions, filepath.FromSlash(rel)))
	if err != nil {
		return fmt.Errorf("cannot read Codex log %s: %w", rel, err)
	}
	defer func() { _ = f.Close() }()
	br := bufio.NewReaderSize(f, 256<<10)
	for n := 1; ; n++ {
		line, err := br.ReadBytes('\n')
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("cannot read Codex log %s: %w", rel, err)
		}
		if err := visit(line, n); err != nil {
			return err
		}
	}
}

// scanCodexUsage returns one rollout's latest usage event, or nil when it has none. Only lines naming token_count are
// decoded (#742), and the first that cannot be judged ends the scan, since it hides the latest reading.
func scanCodexUsage(sessions, rel string) (*codexEvent, error) {
	var best *codexEvent
	err := eachRolloutLine(sessions, rel, func(line []byte, n int) error {
		if !bytes.Contains(line, tokenCountMarker) {
			return nil
		}
		var l codexLine
		if err := json.Unmarshal(line, &l); err != nil {
			return fmt.Errorf("unparseable Codex log line (%s line %d): %w", rel, n, err)
		}
		if l.Payload.Type != "token_count" {
			return nil
		}
		ev, err := usageEvent(l, rel, n)
		if err == nil && ev != nil && (best == nil || ev.after(*best)) {
			best = ev
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return best, nil
}

// scanCodexFile reads one rollout for token accounting: its header line, then every complete line.
func scanCodexFile(sessions, rel string) codexFile {
	var out codexFile
	err := eachRolloutLine(sessions, rel, func(line []byte, n int) error {
		if n == 1 {
			out.readMeta(line, rel)
		}
		out.readTokens(line, rel, n)
		return nil
	})
	if err != nil {
		out.damage = append(out.damage, tokenDamage{reason: err.Error()})
	}
	return out
}

// readMeta takes the session's initial folder from line 1; without it no total in the file can be placed (D6).
func (out *codexFile) readMeta(line []byte, rel string) {
	var meta struct {
		Type    string `json:"type"`
		Payload struct {
			Cwd string `json:"cwd"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(line, &meta); err != nil || meta.Type != "session_meta" || !filepath.IsAbs(meta.Payload.Cwd) {
		out.damage = append(out.damage, tokenDamage{reason: fmt.Sprintf("Codex log without a readable session header (%s line 1)", rel)})
		return
	}
	out.cwd = filepath.Clean(meta.Payload.Cwd)
}

// readTokens classifies every complete line for token accounting, apart from any byte filter (review R1 on PR
// #762): every line Codex writes is a JSON object with a non-empty string type, and every event_msg's payload is an
// object with one too. A line is either such a record that is no token_count, or a token_count whose total is
// validated; anything else is damage for the session (placed by its header, else every worktree).
func (out *codexFile) readTokens(line []byte, rel string, n int) {
	where := fmt.Sprintf("%s line %d", rel, n)
	damage := func(format string, args ...any) {
		out.damage = append(out.damage, tokenDamage{cwd: out.cwd, reason: fmt.Sprintf(format, args...)})
	}
	var l struct {
		Type      json.RawMessage `json:"type"`
		Timestamp json.RawMessage `json:"timestamp"`
		Payload   json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(line, &l); err != nil {
		damage("unparseable Codex log line (%s): %v", where, err)
		return
	}
	typ, ok := nonEmptyString(l.Type)
	if !ok {
		damage("Codex log line without a type (%s)", where)
		return
	}
	if typ != "event_msg" {
		return
	}
	var p struct {
		Type json.RawMessage `json:"type"`
		Info json.RawMessage `json:"info"`
	}
	if err := json.Unmarshal(l.Payload, &p); err != nil {
		damage("Codex event without a readable payload (%s)", where)
		return
	}
	ptype, ok := nonEmptyString(p.Type)
	if !ok {
		damage("Codex event without a payload type (%s)", where)
		return
	}
	if ptype != "token_count" {
		return
	}
	info := bytes.TrimSpace(p.Info)
	if len(info) == 0 || bytes.Equal(info, []byte("null")) {
		return
	}
	ts, _ := nonEmptyString(l.Timestamp)
	t, err := parseCodexTotals(info, ts)
	if err != nil {
		damage("unreadable Codex token total (%s): %v", where, err)
		return
	}
	out.totals = t // the last total in the file is the session's running total
}

// nonEmptyString reads raw as a JSON string; absent, null, another JSON type or "" is not one.
func nonEmptyString(raw json.RawMessage) (string, bool) {
	var s string
	if json.Unmarshal(raw, &s) != nil || s == "" {
		return "", false
	}
	return s, true
}

func parseCodexTotals(info json.RawMessage, timestamp string) (*codexTotals, error) {
	var i struct {
		Total *struct {
			Input       json.RawMessage `json:"input_tokens"`
			CachedInput json.RawMessage `json:"cached_input_tokens"`
			Output      json.RawMessage `json:"output_tokens"`
		} `json:"total_token_usage"`
	}
	if err := json.Unmarshal(info, &i); err != nil {
		return nil, err
	}
	if i.Total == nil {
		return nil, errors.New("total_token_usage missing")
	}
	at, err := parseReadingTime(timestamp)
	if err != nil {
		return nil, err
	}
	t := &codexTotals{at: at}
	for _, c := range []struct {
		name string
		raw  json.RawMessage
		dst  **int64
	}{{"input_tokens", i.Total.Input, &t.input}, {"cached_input_tokens", i.Total.CachedInput, &t.cachedInput}, {"output_tokens", i.Total.Output, &t.output}} {
		v, err := parseCount(c.raw)
		if err != nil {
			return nil, fmt.Errorf("%s %w", c.name, err)
		}
		*c.dst = v
	}
	return t, nil
}

// usageEvent is a token_count line's usage reading, or nil when its rate_limits are absent or null.
func usageEvent(l codexLine, rel string, n int) (*codexEvent, error) {
	limits := bytes.TrimSpace(l.Payload.RateLimits)
	if len(limits) == 0 || bytes.Equal(limits, []byte("null")) {
		return nil, nil
	}
	at, err := time.Parse(time.RFC3339Nano, l.Timestamp)
	if err != nil {
		return nil, fmt.Errorf("usage event without a readable timestamp (%s line %d)", rel, n)
	}
	if err := encodable(at); err != nil {
		return nil, fmt.Errorf("usage event timestamp cannot be reported (%s line %d): %w", rel, n, err)
	}
	return &codexEvent{at: at, rel: rel, line: n, limits: limits}, nil
}

type codexWindow struct {
	UsedPercent   *float64 `json:"used_percent"`
	WindowMinutes *int64   `json:"window_minutes"`
	ResetsAt      *int64   `json:"resets_at"`
}

type codexLimits struct {
	Primary   *codexWindow `json:"primary"`
	Secondary *codexWindow `json:"secondary"`
	PlanType  *string      `json:"plan_type"`
}

// parseCodexLimits validates one rate_limits object (design D4): used_percent present, finite and nonnegative, with
// values above 100 kept, since Codex reports use past the limit.
func parseCodexLimits(raw json.RawMessage) ([]Window, string, error) {
	var lim codexLimits
	if err := json.Unmarshal(raw, &lim); err != nil {
		return nil, "", err
	}
	var windows []Window
	for _, named := range []struct {
		name string
		w    *codexWindow
	}{{"primary", lim.Primary}, {"secondary", lim.Secondary}} {
		if named.w == nil {
			continue
		}
		w := named.w
		if w.UsedPercent == nil || math.IsNaN(*w.UsedPercent) || math.IsInf(*w.UsedPercent, 0) || *w.UsedPercent < 0 {
			return nil, "", fmt.Errorf("%s used_percent missing, negative or not finite", named.name)
		}
		if w.WindowMinutes == nil || *w.WindowMinutes <= 0 {
			return nil, "", fmt.Errorf("%s window_minutes missing or not positive", named.name)
		}
		if w.ResetsAt == nil || *w.ResetsAt < 0 {
			return nil, "", fmt.Errorf("%s resets_at missing or negative", named.name)
		}
		out := Window{Window: named.name, UsedPercent: w.UsedPercent, WindowMinutes: w.WindowMinutes}
		// 0 is the Unix epoch: no reset time, not a reset in 1970.
		if *w.ResetsAt != 0 {
			t := time.Unix(*w.ResetsAt, 0).UTC()
			if err := encodable(t); err != nil {
				return nil, "", fmt.Errorf("%s resets_at cannot be reported: %w", named.name, err)
			}
			out.ResetsAt = &t
		}
		windows = append(windows, out)
	}
	if len(windows) == 0 {
		return nil, "", errors.New("no usage windows")
	}
	plan := ""
	if lim.PlanType != nil {
		plan = *lim.PlanType
	}
	return windows, plan, nil
}
