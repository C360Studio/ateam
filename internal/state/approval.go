package state

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/c360studio/ateam/internal/review"
	"github.com/c360studio/ateam/internal/testspec"
)

// Approval states a change's proposal.md `Approved-by:` line can be in (#272 D3).
const (
	ApprovalUnapproved = "unapproved" // the line is empty or absent
	ApprovalApproved   = "approved"   // filled, and its digest matches proposal.md, design.md and the spec deltas
	ApprovalStale      = "stale"      // filled with a digest that no longer matches
	ApprovalUnbound    = "unbound"    // filled without a digest (D4 A: warns, never fails)
	ApprovalUnnamed    = "unnamed"    // a digest with no approver: names no one, so never an approval (#623 D3)
	// ApprovalJudged is a `Judged-by:` line bound to the current digest, counted only while the review policy sets
	// hold_my_beer and `Approved-by:` is empty (#424 D2 A). It is never the owner's approval.
	ApprovalJudged = "judged"
)

// Approval is what a change's `Approved-by:` line says and whether it still holds.
type Approval struct {
	Name    string `json:"name,omitempty"`    // approver and date, without the digest token
	Digest  string `json:"digest,omitempty"`  // the 12 hex the line carries
	Current string `json:"current,omitempty"` // the 12 hex of proposal.md, design.md and the spec deltas now
	State   string `json:"state,omitempty"`
	// File and At are set on stale only: the file that changed and the last commit touching it (sha7) or
	// "uncommitted".
	File string `json:"file,omitempty"`
	At   string `json:"at,omitempty"`
	// JudgedBy is the filled `Judged-by:` value, whatever the opt-in says, so spec-check can fail it while the opt-in
	// is off. Judged says Name and Digest come from that line: `Approved-by:` is empty and hold_my_beer is on.
	JudgedBy string `json:"judged_by,omitempty"`
	Judged   bool   `json:"judged,omitempty"`
}

var digestTokenRe = regexp.MustCompile(`^sha256:([0-9a-f]+)$`)

// approvalLine returns the index of the first `Approved-by:` line outside code fences, or -1.
func approvalLine(lines []string) int { return headerLine(lines, "Approved-by:") }

// headerLine returns the index of the first line outside code fences starting with prefix, or -1. A candidate line
// is unfenced when appending it to the lines before it adds one line to what testspec.EachUnfencedLine visits.
func headerLine(lines []string, prefix string) int {
	for i, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), prefix) {
			continue
		}
		if i == 0 {
			return 0
		}
		before, with := 0, 0
		testspec.EachUnfencedLine(strings.Join(lines[:i], "\n"), func(string) { before++ })
		testspec.EachUnfencedLine(strings.Join(lines[:i+1], "\n"), func(string) { with++ })
		if with > before {
			return i
		}
	}
	return -1
}

// ApprovalDigest is the 12-hex sha256 an approval binds to: proposal.md without its `Approved-by:` and
// `Judged-by:` lines (#424), then design.md when present (nil when absent), then each spec delta in path order
// (#602 D1 A), each LF-normalized and length-prefixed (#272 D1 A). specs is keyed by the path under the change
// directory (SpecDeltaPath); with none the digest is the two-file digest #272 defined. Filling either line never
// changes the digest the other binds to.
func ApprovalDigest(proposal, design []byte, specs map[string][]byte) string {
	lines := strings.Split(strings.ReplaceAll(string(proposal), "\r\n", "\n"), "\n")
	if i := approvalLine(lines); i >= 0 {
		lines = append(lines[:i:i], lines[i+1:]...)
	}
	if i := headerLine(lines, "Judged-by:"); i >= 0 {
		lines = append(lines[:i:i], lines[i+1:]...)
	}
	h := sha256.New()
	p := strings.Join(lines, "\n")
	fmt.Fprintf(h, "proposal.md %d\n%s", len(p), p)
	if design != nil {
		d := strings.ReplaceAll(string(design), "\r\n", "\n")
		fmt.Fprintf(h, "design.md %d\n%s", len(d), d)
	}
	for _, name := range slices.Sorted(maps.Keys(specs)) {
		s := strings.ReplaceAll(string(specs[name]), "\r\n", "\n")
		fmt.Fprintf(h, "%s %d\n%s", name, len(s), s)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// SpecDeltaPath is where OpenSpec keeps a change's delta for capability, relative to the change directory; it is
// the only delta layout `openspec validate` reads, so it is the one the approval digest covers (#602 D1 A).
func SpecDeltaPath(capability string) string { return "specs/" + capability + "/spec.md" }

// readSpecDeltas reads every SpecDeltaPath under the change directory dir, nil when it has none. A capability
// directory without spec.md holds no delta. Any other read error is returned: a delta that cannot be read must not
// be digested as absent, which would turn its edit into an unchanged approval.
func readSpecDeltas(dir string) (map[string][]byte, error) {
	entries, err := os.ReadDir(filepath.Join(dir, "specs"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out map[string][]byte
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		rel := SpecDeltaPath(e.Name())
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = map[string][]byte{}
		}
		out[rel] = b
	}
	return out, nil
}

// parseApproval splits a trailing `sha256:<hex>` token off an `Approved-by:` value (D2 A).
func parseApproval(value string) (name, digest string) {
	value = strings.TrimSpace(value)
	i := strings.LastIndexAny(value, " \t")
	if m := digestTokenRe.FindStringSubmatch(value[i+1:]); m != nil {
		return strings.TrimSpace(value[:i+1]), m[1]
	}
	return value, ""
}

// approvalOf classifies a change's approval from its proposal.md, design.md (nil when absent) and spec deltas. A filled
// `Approved-by:` wins; otherwise a filled `Judged-by:` counts only when holdMyBeer reports the opt-in on, and it is
// called only then, so a proposal without a judge's line never reads the policy.
func approvalOf(proposal, design []byte, specs map[string][]byte, holdMyBeer func() bool) Approval {
	value, _ := ParseProposal(proposal)
	a := Approval{Current: ApprovalDigest(proposal, design, specs), JudgedBy: testspec.JudgedBy(string(proposal))}
	if value == "" && a.JudgedBy != "" && holdMyBeer() {
		value, a.Judged = a.JudgedBy, true
	}
	a.Name, a.Digest = parseApproval(value)
	switch {
	case a.Name == "" && a.Digest == "":
		a.State = ApprovalUnapproved
	case a.Digest == "":
		a.State = ApprovalUnbound
	case a.Name == "":
		a.State = ApprovalUnnamed
	case a.Digest == a.Current && a.Judged:
		a.State = ApprovalJudged
	case a.Digest == a.Current:
		a.State = ApprovalApproved
	default:
		a.State = ApprovalStale
	}
	return a
}

// holdMyBeerOn reports whether a review policy's bytes set hold_my_beer (#424). Absent or invalid bytes are off, so
// a judge's line then fails spec-check instead of counting as approval; doctor --check reports an invalid policy.
func holdMyBeerOn(policy []byte) bool {
	p, err := review.ParsePolicy(policy)
	return err == nil && p.HoldMyBeer
}

// staleSource names the file a stale approval's change touched, relative to the change directory, and where:
// "uncommitted" when the working tree differs from HEAD, else the sha7 of the last commit touching it. It runs git
// only on the stale path (D3). design.md and the specs directory are always inspected: deleting either makes the
// approval stale too, and git reports an absent path (#602).
func staleSource(ctx context.Context, root, dir string) (file, at string) {
	const unknown = "proposal.md, design.md or specs/"
	pathspecs := []string{"proposal.md", "design.md", "specs"}
	for _, f := range pathspecs {
		// -uall names an untracked spec delta itself, not its collapsed directory.
		out, ok := gitOutput(ctx, root, "status", "--porcelain", "--untracked-files=all", "--", path.Join(dir, f))
		if !ok {
			return unknown, "uncommitted" // not a git checkout: nothing is committed
		}
		first, _, _ := strings.Cut(string(out), "\n")
		if len(first) > 3 {
			p := first[3:] // porcelain v1: two status letters and a space, then the root-relative path
			if _, renamed, ok := strings.Cut(p, " -> "); ok {
				p = renamed
			}
			return strings.TrimPrefix(p, dir+"/"), "uncommitted"
		}
	}
	args := []string{"log", "-1", "--format=%H", "--name-only", "--"}
	for _, f := range pathspecs {
		args = append(args, path.Join(dir, f))
	}
	out, ok := gitOutput(ctx, root, args...)
	fields := strings.Fields(string(out))
	if !ok || len(fields) < 2 {
		return unknown, "uncommitted"
	}
	// The newest commit can touch several; proposal.md is named first, then design.md, then the first spec delta.
	for _, f := range fields[1:] {
		switch f = strings.TrimPrefix(f, dir+"/"); {
		case f == "proposal.md":
			return f, sha7(fields[0])
		case f == "design.md", file == "":
			file = f
		}
	}
	return file, sha7(fields[0])
}

// approvalHold is the hold the protocol writes on a change's first task until the owner approves.
const approvalHold = "Hold: OPEN-Q proposal awaits owner approval"

// ApproveEdits fills proposal.md's first unfenced `Approved-by:` line in the bound form
// `Approved-by: <name> (<YYYY-MM-DD>) sha256:<12 hex>` and removes the approval hold from tasks.md, the one
// owner edit that approves a change. It is pure so #181's handler can apply it to blobs it fetched; design is nil
// when the change has no design.md, and specs holds its spec deltas as ApprovalDigest takes them. It errors when either line is missing; other OPEN-Q holds are owner
// decisions and stay.
func ApproveEdits(proposal, design, tasks []byte, specs map[string][]byte, name string, date time.Time) (newProposal, newTasks []byte, err error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil, fmt.Errorf("approve: empty approver name")
	}
	pLines := strings.Split(string(proposal), "\n")
	i := approvalLine(pLines)
	if i < 0 {
		return nil, nil, fmt.Errorf("approve: proposal.md has no Approved-by: line outside code fences")
	}
	_, holds, err := ParseTasksMarkdown("tasks.md", tasks)
	if err != nil {
		return nil, nil, fmt.Errorf("approve: %w", err)
	}
	holdLine := 0
	for _, h := range holds {
		if strings.HasPrefix(h.Text, approvalHold) {
			holdLine = h.Line
			break
		}
	}
	if holdLine == 0 {
		return nil, nil, fmt.Errorf("approve: tasks.md has no open %q line", approvalHold)
	}

	line := pLines[i]
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	cr := ""
	if strings.HasSuffix(line, "\r") {
		cr = "\r"
	}
	pLines[i] = fmt.Sprintf("%sApproved-by: %s (%s) sha256:%s%s", indent, name, date.Format("2006-01-02"), ApprovalDigest(proposal, design, specs), cr)

	tLines := strings.Split(string(tasks), "\n")
	raw := tLines[holdLine-1]
	cr = ""
	if strings.HasSuffix(raw, "\r") {
		raw, cr = strings.TrimSuffix(raw, "\r"), "\r"
	}
	pos := strings.Index(raw, approvalHold)
	if pos < 0 {
		return nil, nil, fmt.Errorf("approve: tasks.md line %d does not carry %q verbatim", holdLine, approvalHold)
	}
	rest := strings.TrimPrefix(raw[pos+len(approvalHold):], ".") // the hold leading a task's text ends in a period
	kept := strings.TrimRight(raw[:pos], " \t")
	if r := strings.TrimSpace(rest); r != "" {
		kept += " " + r
	}
	if strings.TrimSpace(kept) == "" {
		tLines = append(tLines[:holdLine-1:holdLine-1], tLines[holdLine:]...)
	} else {
		tLines[holdLine-1] = kept + cr
	}
	return []byte(strings.Join(pLines, "\n")), []byte(strings.Join(tLines, "\n")), nil
}
