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
	"strings"
	"time"
)

const (
	codexSource    = "Codex rollout token_count events"
	codexStability = "observed format"
)

func readCodex() Host { return readCodexWith(scanCodexFile) }

// readCodexWith is readCodex taking each file's scan from scan, which the Reader serves from its memo.
func readCodexWith(scan func(sessions, rel string) codexFile) Host {
	sessions, err := codexSessionsDir()
	if err != nil {
		return unknown("codex", codexSource, codexStability, err.Error())
	}
	rels, err := listRollouts(sessions)
	if err != nil {
		return unknown("codex", codexSource, codexStability, err.Error())
	}
	return selectCodexFiles(rels, func(rel string) codexFile { return scan(sessions, rel) })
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

// selectCodex scans every listed file and reports the latest token_count event with non-null rate_limits. Any file
// that cannot be read, or usage line that cannot be ordered, makes the host unknown, since either could hide the
// latest reading; a malformed latest reading is unknown too, never replaced by an older one.
func selectCodex(sessions string, rels []string) Host {
	return selectCodexFiles(rels, func(rel string) codexFile { return scanCodexFile(sessions, rel) })
}

// selectCodexFiles is selectCodex over per-file scans, which the Reader takes from its memo (#745 D2, D5).
func selectCodexFiles(rels []string, scan func(rel string) codexFile) Host {
	var best *codexEvent
	for _, rel := range rels {
		f := scan(rel)
		if f.evErr != nil {
			return unknown("codex", codexSource, codexStability, f.evErr.Error())
		}
		if f.ev != nil && (best == nil || f.ev.after(*best)) {
			best = f.ev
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
	Type      json.RawMessage `json:"type"` // judged for tokens only, so the usage reading decodes as before
	Timestamp string          `json:"timestamp"`
	Payload   struct {
		Type       string          `json:"type"`
		RateLimits json.RawMessage `json:"rate_limits"`
		Info       json.RawMessage `json:"info"`
	} `json:"payload"`
}

var tokenCountMarker = []byte(`"token_count"`)

// codexFile is what one pass over a rollout yields: its latest usage event or the fault that hides it (#742), and,
// for per-run tokens (#745 D2), the session's initial folder, its last running total and any token damage. The two
// purposes keep separate errors, so a fault only token accounting judges never changes the usage reading.
type codexFile struct {
	ev     *codexEvent
	evErr  error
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

// scanCodexFile reads one rollout once. Lines are read without a length limit (tool output lines exceed 64 KiB);
// only the first line (session_meta) and lines naming token_count are decoded; nothing else is kept. Codex appends
// while we read, so a final line without its newline may be half written and is not judged.
func scanCodexFile(sessions, rel string) codexFile {
	var out codexFile
	f, err := os.Open(filepath.Join(sessions, filepath.FromSlash(rel)))
	if err != nil {
		out.evErr = fmt.Errorf("cannot read Codex log %s: %w", rel, err)
		out.damage = append(out.damage, tokenDamage{reason: out.evErr.Error()})
		return out
	}
	defer func() { _ = f.Close() }()
	br := bufio.NewReader(f)
	for n := 1; ; n++ {
		line, readErr := br.ReadBytes('\n')
		if readErr != nil && readErr != io.EOF {
			out.evErr = fmt.Errorf("cannot read Codex log %s: %w", rel, readErr)
			out.damage = append(out.damage, tokenDamage{reason: out.evErr.Error()})
			return out
		}
		if readErr == nil {
			if n == 1 {
				out.readMeta(line, rel)
			}
			if bytes.Contains(line, tokenCountMarker) {
				out.readTokenCount(line, rel, n)
			} else {
				out.judgeOther(line, rel, n)
			}
		}
		if readErr == io.EOF {
			return out
		}
	}
}

// judgeOther checks a complete line that names no token_count (review R1 on PR #762): every line Codex writes is a
// JSON object with a string type, so anything else could be a token total that lost its marker and is damage for the
// session's tokens. The usage reading never judged these lines and still does not.
func (out *codexFile) judgeOther(line []byte, rel string, n int) {
	var l struct {
		Type json.RawMessage `json:"type"`
	}
	if err := json.Unmarshal(line, &l); err != nil {
		out.damage = append(out.damage, tokenDamage{cwd: out.cwd, reason: fmt.Sprintf("unparseable Codex log line (%s line %d): %v", rel, n, err)})
		return
	}
	var typ string
	if json.Unmarshal(l.Type, &typ) != nil || typ == "" {
		out.damage = append(out.damage, tokenDamage{cwd: out.cwd, reason: fmt.Sprintf("Codex log line without a type (%s line %d)", rel, n)})
	}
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

func (out *codexFile) readTokenCount(line []byte, rel string, n int) {
	var l codexLine
	if err := json.Unmarshal(line, &l); err != nil {
		err = fmt.Errorf("unparseable Codex log line (%s line %d): %w", rel, n, err)
		if out.evErr == nil {
			out.evErr = err
		}
		out.damage = append(out.damage, tokenDamage{cwd: out.cwd, reason: err.Error()})
		return
	}
	var typ string
	if json.Unmarshal(l.Type, &typ) != nil || typ == "" {
		out.damage = append(out.damage, tokenDamage{cwd: out.cwd, reason: fmt.Sprintf("Codex log line without a type (%s line %d)", rel, n)})
	}
	if l.Payload.Type != "token_count" {
		return
	}
	if out.evErr == nil {
		ev, err := usageEvent(l, rel, n)
		if err != nil {
			out.evErr = err
		} else if ev != nil && (out.ev == nil || ev.after(*out.ev)) {
			out.ev = ev
		}
	}
	info := bytes.TrimSpace(l.Payload.Info)
	if len(info) == 0 || bytes.Equal(info, []byte("null")) {
		return
	}
	t, err := parseCodexTotals(info, l.Timestamp)
	if err != nil {
		out.damage = append(out.damage, tokenDamage{cwd: out.cwd, reason: fmt.Sprintf("unreadable Codex token total (%s line %d): %v", rel, n, err)})
		return
	}
	out.totals = t // the last total in the file is the session's running total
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
