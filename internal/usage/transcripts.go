package usage

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	transcriptSource    = "Claude Code session transcripts"
	transcriptStability = "observed format"
)

// claudeRecord is one assistant response's token usage as Claude Code's transcript recorded it (#745 D1). A nil
// count was not recorded, which is never the same as a recorded 0.
type claudeRecord struct {
	id, session, cwd                     string
	at                                   time.Time
	rel                                  string
	line                                 int
	input, cacheWrite, cacheRead, output *int64
}

// after orders two lines of one response: later timestamp, then greater path, then later line, so the copy kept
// never depends on the order files are visited in.
func (r claudeRecord) after(o claudeRecord) bool {
	if !r.at.Equal(o.at) {
		return r.at.After(o.at)
	}
	if r.rel != o.rel {
		return r.rel > o.rel
	}
	return r.line > o.line
}

// claudeFile is one transcript's records, a response split over several lines once per line, and its damage; the
// report counts each response once across all files.
type claudeFile struct {
	records []claudeRecord
	damage  []tokenDamage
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

// claudeSlug is the folder name Claude Code gives a session started in dir: every character other than an ASCII
// letter or digit becomes '-'.
// shortcut: very long paths, which Claude Code shortens with a hash, are not matched; upgrade when a user's repository
// path is that long.
func claudeSlug(dir string) string {
	b := []byte(dir)
	for i, c := range b {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			b[i] = '-'
		}
	}
	return string(b)
}

// listTranscripts returns every *.jsonl (sessions and their subagents) under each project folder whose name starts
// with one of the worktrees' slugs, as paths relative to projects. An absent projects folder means no sessions; any
// other listing fault is returned, since an unlisted file could hold any worktree's tokens (D6).
func listTranscripts(projects string, worktrees []string) ([]string, error) {
	entries, err := os.ReadDir(projects)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read Claude Code projects folder: %w", err)
	}
	var rels []string
	for _, e := range entries {
		if !e.IsDir() || !hasSlugPrefix(e.Name(), worktrees) {
			continue
		}
		err := filepath.WalkDir(filepath.Join(projects, e.Name()), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type().IsRegular() && strings.HasSuffix(d.Name(), ".jsonl") {
				rel, err := filepath.Rel(projects, path)
				if err != nil {
					return err
				}
				rels = append(rels, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("cannot read Claude Code transcripts: %w", err)
		}
	}
	return rels, nil
}

func hasSlugPrefix(name string, worktrees []string) bool {
	for _, w := range worktrees {
		if strings.HasPrefix(name, claudeSlug(w)) {
			return true
		}
	}
	return false
}

// scanTranscript reads one transcript once and judges every complete line, whatever its spacing (review R1 on PR
// #762): every line Claude Code writes is a JSON object with a string type, so anything else is damage, never a line
// to skip. A final line without its newline is still being written and is not judged. A damaged line whose folder is
// readable is damage for that folder; one whose folder is lost, or a file that cannot be read, could belong to any
// worktree (D6).
func scanTranscript(projects, rel string) claudeFile {
	var out claudeFile
	f, err := os.Open(filepath.Join(projects, filepath.FromSlash(rel)))
	if err != nil {
		out.damage = append(out.damage, tokenDamage{reason: fmt.Sprintf("cannot read Claude Code transcript %s: %v", rel, err)})
		return out
	}
	defer func() { _ = f.Close() }()
	br := bufio.NewReader(f)
	for n := 1; ; n++ {
		line, readErr := br.ReadBytes('\n')
		if readErr != nil && readErr != io.EOF {
			out.damage = append(out.damage, tokenDamage{reason: fmt.Sprintf("cannot read Claude Code transcript %s: %v", rel, readErr)})
			return out
		}
		if readErr == nil {
			rec, ok, dmg := parseTranscriptLine(line, rel, n)
			switch {
			case dmg != nil:
				out.damage = append(out.damage, *dmg)
			case ok:
				out.records = append(out.records, rec)
			}
		}
		if readErr == io.EOF {
			return out
		}
	}
}

// parseTranscriptLine returns the line's record, ok false for a line that is not an assistant response with usage,
// or the damage it carries. The folder is read first, so every later fault can be placed.
func parseTranscriptLine(line []byte, rel string, n int) (rec claudeRecord, ok bool, dmg *tokenDamage) {
	where := fmt.Sprintf("%s line %d", rel, n)
	var l struct {
		Type      json.RawMessage `json:"type"`
		Cwd       json.RawMessage `json:"cwd"`
		SessionID json.RawMessage `json:"sessionId"`
		Timestamp json.RawMessage `json:"timestamp"`
		Message   json.RawMessage `json:"message"`
	}
	if err := json.Unmarshal(line, &l); err != nil {
		return rec, false, &tokenDamage{reason: fmt.Sprintf("unparseable Claude Code transcript line (%s): %v", where, err)}
	}
	var cwd string
	if json.Unmarshal(l.Cwd, &cwd) != nil || !filepath.IsAbs(cwd) {
		cwd = "" // unplaceable unless the line proves to be no token record
	} else {
		cwd = filepath.Clean(cwd)
	}
	var typ string
	if json.Unmarshal(l.Type, &typ) != nil || typ == "" {
		return rec, false, &tokenDamage{cwd: cwd, reason: fmt.Sprintf("Claude Code transcript line without a type (%s)", where)}
	}
	if typ != "assistant" {
		return rec, false, nil
	}
	var msg struct {
		ID    json.RawMessage `json:"id"`
		Usage *struct {
			Input      json.RawMessage `json:"input_tokens"`
			CacheWrite json.RawMessage `json:"cache_creation_input_tokens"`
			CacheRead  json.RawMessage `json:"cache_read_input_tokens"`
			Output     json.RawMessage `json:"output_tokens"`
		} `json:"usage"`
	}
	msgErr := json.Unmarshal(l.Message, &msg)
	if msgErr == nil && msg.Usage == nil {
		return rec, false, nil // no usage recorded: not a token record
	}
	if cwd == "" {
		return rec, false, &tokenDamage{reason: fmt.Sprintf("Claude Code response without a readable folder (%s)", where)}
	}
	bad := func(what string) (claudeRecord, bool, *tokenDamage) {
		return claudeRecord{}, false, &tokenDamage{cwd: cwd, reason: fmt.Sprintf("Claude Code response with %s (%s)", what, where)}
	}
	if msgErr != nil {
		return bad("an unreadable message")
	}
	rec = claudeRecord{cwd: cwd, rel: rel, line: n}
	if json.Unmarshal(msg.ID, &rec.id) != nil || rec.id == "" {
		return bad("no message id")
	}
	if json.Unmarshal(l.SessionID, &rec.session) != nil || rec.session == "" {
		return bad("no session id")
	}
	var ts string
	if json.Unmarshal(l.Timestamp, &ts) != nil {
		return bad("no timestamp")
	}
	at, err := parseReadingTime(ts)
	if err != nil {
		return bad(err.Error())
	}
	rec.at = at
	for _, c := range []struct {
		name string
		raw  json.RawMessage
		dst  **int64
	}{
		{"input_tokens", msg.Usage.Input, &rec.input},
		{"cache_creation_input_tokens", msg.Usage.CacheWrite, &rec.cacheWrite},
		{"cache_read_input_tokens", msg.Usage.CacheRead, &rec.cacheRead},
		{"output_tokens", msg.Usage.Output, &rec.output},
	} {
		v, err := parseCount(c.raw)
		if err != nil {
			return bad(c.name + " " + err.Error())
		}
		*c.dst = v
	}
	return rec, true, nil
}
