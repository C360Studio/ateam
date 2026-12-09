package state

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/c360studio/ateam/internal/testspec"
)

// Ruling is one judge ruling comment a sync read (#741 D5): a comment whose first line starts `Question:` and that
// carries an unfenced `Ruling:` line.
type Ruling struct {
	Question string    `json:"question"`
	Ruling   string    `json:"ruling"`
	URL      string    `json:"url,omitempty"`
	At       time.Time `json:"at,omitzero"`
}

// rulingTextCap bounds each cached ruling field; the full text stays on the forge behind URL.
const rulingTextCap = 300

// judgeRulings returns the ruling comments among comments, in their order.
func judgeRulings(comments []forgeComment) []Ruling {
	var out []Ruling
	for _, c := range comments {
		body := strings.TrimSpace(strings.ReplaceAll(c.Body, "\r\n", "\n"))
		first, _, _ := strings.Cut(body, "\n")
		question, ok := cutPrefixFold(strings.TrimSpace(first), "Question:")
		if !ok {
			continue
		}
		ruling := ""
		testspec.EachUnfencedLine(body, func(line string) {
			if ruling != "" {
				return
			}
			if r, ok := cutPrefixFold(strings.TrimSpace(line), "Ruling:"); ok && r != "" {
				ruling = r
			}
		})
		if ruling == "" {
			continue
		}
		out = append(out, Ruling{Question: capRunes(question, rulingTextCap), Ruling: capRunes(ruling, rulingTextCap),
			URL: c.link(), At: c.created()})
	}
	return out
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) < len(prefix) || !strings.EqualFold(s[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(s[len(prefix):]), true
}

func capRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

// gateApprovalRe is scripts/gate-files.sh's approval capture (line 152): the comment begins, after leading
// whitespace, with the prefix and a 7–40 hex sha not followed by a letter or digit. RE2 has no lookahead, so the
// trailing class stands in for it.
var gateApprovalRe = regexp.MustCompile(`^gate-change-approved: ([0-9a-fA-F]{7,40})(?:[^0-9a-zA-Z]|$)`)

// gateApprovedSHA returns the lowercased sha the newest approval comment names, "" when none does. A newer approval
// for another sha replaces an older one, as in the script.
func gateApprovedSHA(comments []forgeComment) string {
	sha := ""
	for _, c := range comments {
		if m := gateApprovalRe.FindStringSubmatch(strings.TrimLeftFunc(c.Body, unicode.IsSpace)); m != nil {
			sha = strings.ToLower(m[1])
		}
	}
	return sha
}

// gatePatternRe finds the gate-file pattern in scripts/gate-files.sh: `readonly gate='<ERE>'`.
var gatePatternRe = regexp.MustCompile(`(?m)^readonly gate='([^']+)'\s*$`)

const gateFilesScript = "scripts/gate-files.sh"

// prGateFiles returns the gate files an open PR changes at head (#741 D3): every path, both sides of a rename,
// changed from head's merge base with baseRef, matched against the pattern in head's own scripts/gate-files.sh,
// which is the copy CI runs. known is false when any of that cannot be read, which never means "no gate files".
func prGateFiles(ctx context.Context, dir, baseRef, head string) (files []string, known bool) {
	head, baseRef = strings.TrimSpace(head), strings.TrimSpace(baseRef)
	if head == "" || baseRef == "" {
		return nil, false
	}
	if _, ok := gitOutput(ctx, dir, "rev-parse", "--verify", "--quiet", head+"^{commit}"); !ok {
		return nil, false
	}
	script, ok := gitOutput(ctx, dir, "show", head+":"+gateFilesScript)
	if !ok {
		return nil, false
	}
	m := gatePatternRe.FindSubmatch(script)
	if m == nil {
		return nil, false
	}
	pattern, err := regexp.Compile(string(m[1]))
	if err != nil {
		return nil, false
	}
	base, ok := gitOutput(ctx, dir, "merge-base", baseRef, head)
	if !ok {
		return nil, false
	}
	out, ok := gitOutput(ctx, dir, "diff", "--name-status", "-M", "-z", strings.TrimSpace(string(base)), head)
	if !ok {
		return nil, false
	}
	seen := map[string]bool{}
	fields := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	for i := 0; i < len(fields); i++ {
		status := fields[i]
		if status == "" {
			continue
		}
		// -z prints the status, then one path, or two for a rename or copy (old, then new).
		n := 1
		if status[0] == 'R' || status[0] == 'C' {
			n = 2
		}
		for j := 0; j < n && i+1 < len(fields); j++ {
			i++
			if p := fields[i]; pattern.MatchString(p) && !seen[p] {
				seen[p] = true
				files = append(files, p)
			}
		}
	}
	return files, true
}
