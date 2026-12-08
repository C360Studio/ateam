package state

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/c360studio/ateam/internal/testspec"
)

// HoldItem represents an active Hold: marker inside an open Markdown task.
type HoldItem struct {
	File       string `json:"file"`
	Line       int    `json:"line"`
	TaskNumber string `json:"task_number,omitempty"`
	Text       string `json:"text"`
}

// OpenSpecCaveat represents a flagged open task or Hold: line in an OpenSpec change.
type OpenSpecCaveat struct {
	Marker string `json:"marker"` // WONTDO, HALT, RED, BLOCKED, OPEN-Q
	Line   int    `json:"line"`
	Text   string `json:"text"`
	// Full is the normalized, untruncated task text, for stable identity (Text is for display).
	Full string `json:"-"`
}

// OpenSpecChange summarizes an in-flight OpenSpec change under openspec/changes/<name>.
type OpenSpecChange struct {
	Name           string           `json:"name"`
	CompletedTasks int              `json:"completed_tasks"`
	TotalTasks     int              `json:"total_tasks"`
	Caveats        []OpenSpecCaveat `json:"caveats,omitempty"`
	StrayHolds     []int            `json:"stray_holds,omitempty"`
	// ApprovedBy is the value of the proposal.md `Approved-by:` header, trimmed. It is ""
	// when the header is empty, absent, or proposal.md is missing; the change's
	// `Hold: OPEN-Q` task, not this field, is what keeps an unapproved change open.
	ApprovedBy string `json:"approved_by,omitempty"`
	// Approval says whether that header is bound to the current proposal.md and design.md (#272); it is the zero
	// value when proposal.md is missing.
	Approval Approval `json:"approval,omitzero"`
	// proposalLines is the line count of proposal.md (0 when missing), for the one-page warning.
	proposalLines int
	// designLines is the line count of design.md (0 when missing), for the design length warning.
	designLines int
	// hasProposal and hasDesign say which of proposal.md and design.md exist; a design.md marks the design track.
	hasProposal, hasDesign bool
	// hasDecisions says proposal.md has the decisions heading; decisions holds its bullets (#398).
	hasDecisions bool
	decisions    []string
	// proposal is the proposal.md bytes Approval was computed from, so the board shows exactly the text its digest
	// covers (#464); a second read could return a later save under the first read's digest.
	proposal []byte
}

// maxProposalLines is the one-page limit for proposal.md; spec:check warns, never fails, past it.
const maxProposalLines = 60

// maxDesignLines is the design-track limit for design.md; spec:check warns, never fails, past it.
const maxDesignLines = 120

// decisionsHeading is the proposal section that says in plain words what the owner decides by approving (#398).
// spec:check fails without it on the design track and warns on the quick track.
const decisionsHeading = "## Decisions you are making by approving"

// minDecisionWords is the fewest words a decision bullet carries outside code spans and numbers before spec:check warns.
const minDecisionWords = 5

// maxRequirementChars matches OpenSpec's MAX_REQUIREMENT_TEXT_LENGTH. A delta Requirement over it fails spec:check while
// the change is open, because OpenSpec skips MODIFIED text at change time and refuses it after archive (#556).
const maxRequirementChars = 500

// maxScenarioStepWords is the longest scenario step (a WHEN/THEN/AND line) before spec:check warns.
const maxScenarioStepWords = 60

// ParseDecisions reports whether proposal text has the decisions heading (case-insensitive, outside code
// fences, which testspec.EachUnfencedLine matches by delimiter and length) and returns the bullets under it,
// up to the next `## ` heading.
func ParseDecisions(text string) (found bool, bullets []string) {
	inSection := false
	testspec.EachUnfencedLine(text, func(raw string) {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "## ") {
			inSection = strings.EqualFold(line, decisionsHeading)
			found = found || inSection
			return
		}
		if !inSection {
			return
		}
		for _, marker := range []string{"- ", "* "} {
			if item, ok := strings.CutPrefix(line, marker); ok {
				bullets = append(bullets, strings.TrimSpace(item))
				return
			}
		}
	})
	return found, bullets
}

// plainWords counts the words of s outside backtick code spans that contain a letter, so identifiers in
// backticks and bare numbers do not count as a plain-language statement.
func plainWords(s string) int {
	var b strings.Builder
	inCode := false
	for _, r := range s {
		if r == '`' {
			inCode = !inCode
			b.WriteRune(' ')
			continue
		}
		if !inCode {
			b.WriteRune(r)
		}
	}
	n := 0
	for _, w := range strings.Fields(b.String()) {
		if strings.IndexFunc(w, unicode.IsLetter) >= 0 {
			n++
		}
	}
	return n
}

// deltaLengthFindings returns a failure for each ADDED or MODIFIED Requirement over maxRequirementChars and a
// warning for each scenario step over maxScenarioStepWords in the change's spec deltas.
func deltaLengthFindings(root, change string) (failures, warnings []string, err error) {
	paths, err := filepath.Glob(filepath.Join(root, "openspec", "changes", change, "specs", "*", "spec.md"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(paths)
	for _, abs := range paths {
		rel, err := filepath.Rel(root, abs)
		if err != nil {
			return nil, nil, err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(abs)
		if err != nil {
			return nil, nil, fmt.Errorf("cannot read %s", rel)
		}
		sp, blocks, err := parseSpecBlocks(filepath.Base(filepath.Dir(abs)), rel, data)
		if err != nil {
			return nil, nil, err
		}
		for i, req := range sp.Requirements {
			// shortcut: counts runes where OpenSpec counts UTF-16 units; they differ only past the BMP, when an emoji-heavy Requirement appears.
			if n := utf8.RuneCountInString(requirementBody(blocks[i])); n > maxRequirementChars {
				failures = append(failures, fmt.Sprintf("%s: Requirement %q is %d characters, over the limit of %d; OpenSpec refuses it after archive, so move detail into scenarios or split it", rel, req.Name, n, maxRequirementChars))
			}
			for _, sc := range req.Scenarios {
				for _, step := range sc.Steps {
					if n := len(strings.Fields(step)); n > maxScenarioStepWords {
						warnings = append(warnings, fmt.Sprintf("warning: %s: Requirement %q scenario %q has a %d-word step, over the limit of %d", rel, req.Name, sc.Name, n, maxScenarioStepWords))
					}
				}
			}
		}
	}
	return failures, warnings, nil
}

// ParseProposal returns the first `Approved-by:` header value outside code fences and the
// physical line count (a final newline ends the last line; it does not start another).
func ParseProposal(data []byte) (approvedBy string, lines int) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if text == "" {
		return "", 0
	}
	lines = strings.Count(text, "\n")
	if !strings.HasSuffix(text, "\n") {
		lines++
	}
	return testspec.ApprovedBy(text), lines
}

// IsCompletedUnarchived reports whether all tasks in the change are done and no caveats remain.
func (ch OpenSpecChange) IsCompletedUnarchived() bool {
	return ch.TotalTasks > 0 && ch.CompletedTasks == ch.TotalTasks && len(ch.Caveats) == 0
}

// OpenSpecScenario represents a scenario block (#### Scenario: <Name>) under a requirement.
type OpenSpecScenario struct {
	Name  string   `json:"name"`
	Steps []string `json:"steps,omitempty"`
}

// OpenSpecRequirement represents a normative requirement (### Requirement: <Name>) in a spec.md.
type OpenSpecRequirement struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Spec      string             `json:"spec"`
	Statement string             `json:"statement"`
	Scenarios []OpenSpecScenario `json:"scenarios,omitempty"`
}

// OpenSpecSpec represents a canonical specification file under openspec/specs/<name>/spec.md.
type OpenSpecSpec struct {
	Name         string                `json:"name"`
	Path         string                `json:"path"`
	Purpose      string                `json:"purpose"`
	Requirements []OpenSpecRequirement `json:"requirements,omitempty"`
}

var (
	taskLineRe   = regexp.MustCompile(`^(\s*)- \[(.)\](.*)$`)
	taskNumberRe = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*\.?$`)
	haltWordRe   = regexp.MustCompile(`(?i)\bhalt(s|ed|ing)?\b`)
	redWordRe    = regexp.MustCompile(`\bRED\b`)
	wontdoWordRe = regexp.MustCompile(`(?i)(\bdeliberate|\bnot done\b|\bwont ?do\b)`)
	openQRe      = regexp.MustCompile(`(?i)still open`)
	multiSpaceRe = regexp.MustCompile(`\s+`)
)

type parsedTask struct {
	line      int
	open      bool
	tilde     bool
	first     string
	depth     int
	number    string
	holdLine  int
	holdLines []string
}

// ClassifyTaskLine returns the caveat marker (WONTDO, HALT, RED, OPEN-Q, or "") for an open task's first line.
// BLOCKED comes only from a Hold: line (holdMarker), never from prose such as "blocked" or "hold" (#547).
// RED comes only from the case-sensitive word RED, never from prose such as "red", "failed" or "failing" (#751).
func ClassifyTaskLine(line string) string {
	if strings.Contains(line, "- [~]") {
		return "WONTDO"
	}
	switch {
	case haltWordRe.MatchString(line):
		return "HALT"
	case redWordRe.MatchString(line):
		return "RED"
	case wontdoWordRe.MatchString(line):
		return "WONTDO"
	case openQRe.MatchString(line):
		return "OPEN-Q"
	default:
		return ""
	}
}

// ParseTasksMarkdown parses a tasks.md file according to the SemEngine spec-queue specification.
func ParseTasksMarkdown(relPath string, data []byte) (OpenSpecChange, []HoldItem, error) {
	if !utf8.Valid(data) {
		return OpenSpecChange{}, nil, fmt.Errorf("queue unavailable: cannot read %s", relPath)
	}
	var (
		tasks      []*parsedTask
		strays     []int
		cur        *parsedTask
		belowFirst bool
		doneCount  int
		totalCount int
	)

	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for idx, raw := range lines {
		lineNo := idx + 1
		trimmedLeft := strings.TrimLeft(raw, " \t")
		depth := len(raw) - len(trimmedLeft)

		if m := taskLineRe.FindStringSubmatch(raw); len(m) == 4 {
			box := m[2]
			rest := strings.TrimSpace(m[3])
			words := strings.Fields(rest)
			num := ""
			if len(words) > 0 && taskNumberRe.MatchString(words[0]) {
				num = words[0]
			}
			isOpen := box == " " || box == "~"
			totalCount++
			if box == "x" || box == "X" {
				doneCount++
			}
			cur = &parsedTask{
				line:   lineNo,
				open:   isOpen,
				tilde:  box == "~",
				first:  raw,
				depth:  depth,
				number: num,
			}
			tasks = append(tasks, cur)
		} else if cur != nil && strings.TrimSpace(raw) != "" && depth <= cur.depth {
			cur = nil
		}

		if cur == nil {
			if belowFirst && strings.Contains(raw, "Hold:") {
				strays = append(strays, lineNo)
			}
		} else if cur.holdLine > 0 {
			cur.holdLines = append(cur.holdLines, strings.TrimSpace(raw))
		} else if pos := strings.Index(raw, "Hold:"); pos >= 0 {
			cur.holdLine = lineNo
			cur.holdLines = append(cur.holdLines, strings.TrimSpace(raw[pos:]))
		}

		if strings.HasPrefix(raw, "## ") {
			belowFirst = true
		}
	}

	change := OpenSpecChange{
		CompletedTasks: doneCount,
		TotalTasks:     totalCount,
		StrayHolds:     strays,
	}
	var holds []HoldItem
	for _, t := range tasks {
		if !t.open {
			continue
		}
		firstMarker := ClassifyTaskLine(t.first)
		if firstMarker != "" {
			change.Caveats = append(change.Caveats, OpenSpecCaveat{
				Marker: firstMarker,
				Line:   t.line,
				Text:   cleanTaskText(t.first),
				Full:   normalizeTaskText(t.first),
			})
		}
		if t.holdLine > 0 {
			joined := normalizeHoldPrefix(strings.Join(t.holdLines, " "))
			cleaned := cleanTaskText(joined)
			change.Caveats = append(change.Caveats, OpenSpecCaveat{
				Marker: holdMarker(joined),
				Line:   t.holdLine,
				Text:   cleaned,
				Full:   normalizeTaskText(joined),
			})
			holds = append(holds, HoldItem{
				File:       relPath,
				Line:       t.holdLine,
				TaskNumber: t.number,
				Text:       cleaned,
			})
		}
	}
	return change, holds, nil
}

// holdMarker returns the caveat a hold carries: its leading HALT, RED, or OPEN-Q token (the protocol writes the
// approval hold as `Hold: OPEN-Q proposal awaits owner approval`), else BLOCKED. Only the leading token counts, so a
// hold that merely mentions a failing check stays BLOCKED.
func holdMarker(joined string) string {
	words := strings.Fields(strings.TrimPrefix(joined, "Hold:"))
	if len(words) > 0 {
		switch tok := strings.ToUpper(strings.TrimRight(words[0], ":,;")); tok {
		case "HALT", "RED", "OPEN-Q":
			return tok
		}
	}
	return "BLOCKED"
}

func normalizeHoldPrefix(s string) string {
	s = normalizeTaskText(s)
	if pos := strings.Index(s, "Hold:"); pos >= 0 {
		s = strings.TrimSpace(s[pos:])
	}
	for strings.HasPrefix(s, "Hold:") {
		s = strings.TrimSpace(strings.TrimPrefix(s, "Hold:"))
	}
	if s == "" {
		return "Hold:"
	}
	return "Hold: " + s
}

func cleanTaskText(s string) string {
	s = normalizeTaskText(s)
	if strings.HasSuffix(s, "…") && len(strings.TrimSuffix(s, "…")) <= 104 {
		return s
	}
	if len(s) > 104 {
		i := 104
		for i > 0 && !utf8.RuneStart(s[i]) {
			i--
		}
		if s[i] != ' ' {
			if sp := strings.LastIndexByte(s[:i], ' '); sp > 0 {
				i = sp
			}
		}
		s = strings.TrimRight(s[:i], " \t") + "…"
	}
	return s
}

func normalizeTaskText(s string) string {
	s = taskLineRe.ReplaceAllString(s, "$3")
	s = strings.ReplaceAll(s, "**", "")
	return multiSpaceRe.ReplaceAllString(strings.TrimSpace(s), " ")
}

// ScanOpenSpecQueue scans openspec/changes/*/tasks.md in deterministic order.
func ScanOpenSpecQueue(root string) ([]OpenSpecChange, error) {
	changesDir := filepath.Join(root, "openspec", "changes")
	entries, err := os.ReadDir(changesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("queue unavailable: %w", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "archive" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	var out []OpenSpecChange
	for _, name := range names {
		rel := filepath.ToSlash(filepath.Join("openspec", "changes", name, "tasks.md"))
		abs := filepath.Join(root, filepath.FromSlash(rel))
		var ch OpenSpecChange
		data, err := os.ReadFile(abs)
		switch {
		case err == nil:
			if ch, _, err = ParseTasksMarkdown(rel, data); err != nil {
				return nil, err
			}
		case !os.IsNotExist(err):
			return nil, fmt.Errorf("queue unavailable: cannot read %s", rel)
		}
		ch.Name = name
		propRel := filepath.ToSlash(filepath.Join("openspec", "changes", name, "proposal.md"))
		prop, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(propRel)))
		hasProposal := err == nil
		switch {
		case err == nil:
			ch.ApprovedBy, ch.proposalLines = ParseProposal(prop)
			ch.hasDecisions, ch.decisions = ParseDecisions(string(prop))
		case !os.IsNotExist(err):
			return nil, fmt.Errorf("queue unavailable: cannot read %s", propRel)
		}
		designRel := filepath.ToSlash(filepath.Join("openspec", "changes", name, "design.md"))
		design, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(designRel)))
		switch {
		case err == nil:
			// ParseProposal's physical line count applies to any Markdown file; the header is ignored.
			_, ch.designLines = ParseProposal(design)
		case !os.IsNotExist(err):
			return nil, fmt.Errorf("queue unavailable: cannot read %s", designRel)
		}
		ch.hasProposal, ch.hasDesign = hasProposal, design != nil
		ch.proposal = prop
		if hasProposal {
			specsRel := filepath.ToSlash(filepath.Join("openspec", "changes", name, "specs"))
			specs, err := readSpecDeltas(filepath.Join(root, "openspec", "changes", name))
			if err != nil {
				return nil, fmt.Errorf("queue unavailable: cannot read %s", specsRel)
			}
			ch.Approval = approvalOf(prop, design, specs, func() bool { // design is nil when design.md is absent
				policy, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(reviewPolicyFile)))
				return holdMyBeerOn(policy)
			})
			if ch.Approval.State == ApprovalStale {
				// shortcut: no caller passes a context to the scan (staleSource's git calls carry their own 2s timeout), thread one through when a caller of the scan holds a context.
				ch.Approval.File, ch.Approval.At = staleSource(context.Background(), root, path.Dir(propRel))
			}
		}
		out = append(out, ch)
	}
	return out, nil
}

// WorktreeChange is an in-flight OpenSpec change as one worktree's branch holds it, with its proposal text (#181).
type WorktreeChange struct {
	OpenSpecChange
	Branch   string `json:"branch"`
	Worktree string `json:"worktree"`
	Proposal string `json:"proposal,omitempty"`
}

// ScanWorktreeChanges runs ScanOpenSpecQueue in every worktree on a branch, because a change awaiting approval
// lives on its agent's branch, not in the checkout the board serves. Detached worktrees (review checkouts) are
// left out, since the branch they review is listed already. A worktree whose changes cannot be read is named in
// skipped and the rest are still returned.
func ScanWorktreeChanges(ctx context.Context, root string) (changes []WorktreeChange, skipped []string) {
	for _, wt := range parseWorktrees(runGitOutput(ctx, root, "worktree", "list", "--porcelain")) {
		if wt.Branch == "" {
			continue
		}
		queue, err := ScanOpenSpecQueue(wt.Path)
		if err != nil {
			skipped = append(skipped, fmt.Sprintf("%s: %v", wt.Path, err))
			continue
		}
		for _, ch := range queue {
			// The text is the one read the approval digest covers; a missing proposal.md leaves it empty.
			changes = append(changes, WorktreeChange{OpenSpecChange: ch, Branch: wt.Branch, Worktree: wt.Path, Proposal: string(ch.proposal)})
		}
	}
	return changes, skipped
}

// ScanHolds scans openspec/changes/*/tasks.md for active Hold: lines in open tasks, failing closed on read or parse errors.
func ScanHolds(root string) ([]HoldItem, error) {
	var all []HoldItem
	changesDir := filepath.Join(root, "openspec", "changes")
	entries, err := os.ReadDir(changesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read openspec changes: %w", err)
	}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "archive" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		rel := filepath.ToSlash(filepath.Join("openspec", "changes", e.Name(), "tasks.md"))
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", rel, err)
		}
		ch, holds, err := ParseTasksMarkdown(rel, data)
		if err != nil {
			return nil, err
		}
		if len(ch.StrayHolds) > 0 {
			return nil, fmt.Errorf("%s:%d: Hold: outside task block", rel, ch.StrayHolds[0])
		}
		all = append(all, holds...)
	}
	return all, nil
}

// FormatOpenSpecQueue formats the human-readable spec:queue output and returns whether any caveat was found.
func FormatOpenSpecQueue(changes []OpenSpecChange) (string, bool) {
	var b strings.Builder
	b.WriteString("\nopenspec queue — why each in-flight change is still open\n")
	b.WriteString("-------------------------------------------------------\n\n")
	if len(changes) == 0 {
		b.WriteString("  (queue is empty)\n\n")
		b.WriteString("-------------------------------------------------------\n")
		b.WriteString("  0 change(s) in flight.\n\n")
		return b.String(), false
	}
	foundAny := false
	inFlightCount := 0
	completedCount := 0
	for _, ch := range changes {
		fmt.Fprintf(&b, "  %-42s %d/%d%s\n", ch.Name, ch.CompletedTasks, ch.TotalTasks, approvalLabel(ch.Approval))
		if s := ch.Approval.State; s == ApprovalUnapproved || s == ApprovalStale || s == ApprovalUnnamed {
			fmt.Fprintf(&b, "      %-8s sha256:%s is the current digest to approve with\n", "digest", ch.Approval.Current)
		}
		if ch.IsCompletedUnarchived() {
			completedCount++
			fmt.Fprintf(&b, "      %-8s done, not archived — move openspec/changes/%s to openspec/changes/archive/<date>-%s\n\n", "done", ch.Name, ch.Name)
			continue
		}
		inFlightCount++
		if len(ch.Caveats) == 0 {
			fmt.Fprintf(&b, "      %-8s no halt/hold/deliberate marker in the open tasks\n\n", "ok")
			continue
		}
		foundAny = true
		for _, c := range ch.Caveats {
			fmt.Fprintf(&b, "      %-8s L%-5d %s\n", c.Marker, c.Line, c.Text)
		}
		b.WriteString("\n")
	}
	b.WriteString("-------------------------------------------------------\n")
	if completedCount > 0 {
		fmt.Fprintf(&b, "  %d change(s) in flight, %d completed (done, not archived).\n", inFlightCount, completedCount)
	} else {
		fmt.Fprintf(&b, "  %d change(s) in flight.\n", len(changes))
	}
	if foundAny {
		b.WriteString("  Read the flagged lines before treating any fraction above as \"almost done\".\n")
	}
	b.WriteString("\n")
	return b.String(), foundAny
}

// approvalLabel is the queue's name-line suffix for an approval (D3); unapproved changes already show their hold.
func approvalLabel(a Approval) string {
	kind := "approval"
	if a.Judged {
		kind = "judged approval"
	}
	switch a.State {
	case ApprovalApproved:
		return "  approved sha256:" + a.Digest
	case ApprovalJudged:
		return "  judged by " + a.Name + " sha256:" + a.Digest + ", not owner-approved"
	case ApprovalStale:
		at := "edited at " + a.At
		if a.At == "uncommitted" {
			at = "uncommitted"
		}
		return "  stale " + kind + " (" + a.File + " " + at + ")"
	case ApprovalUnbound:
		return "  " + kind + " unbound"
	case ApprovalUnnamed:
		return "  " + kind + " unnamed"
	}
	return ""
}

// CheckOpenSpec validates OpenSpec specs/changes and fails on any stray Hold: outside task blocks.
// Returns (output, exitCode, error).
func CheckOpenSpec(ctx context.Context, root string) (string, int, error) {
	// 1. Validate openspec/config.yaml and openspec/specs/*/spec.md exist if openspec/ is present.
	strictSkipped := false
	strictOK := "" // "<path>, <version>" once strict validation passed (#264)
	openspecDir := filepath.Join(root, "openspec")
	if info, err := os.Stat(openspecDir); err == nil && info.IsDir() {
		cfgPath := filepath.Join(openspecDir, "config.yaml")
		if _, err := os.Stat(cfgPath); err != nil {
			return "", 1, fmt.Errorf("openspec/config.yaml missing")
		}
		specsDir := filepath.Join(openspecDir, "specs")
		if entries, err := os.ReadDir(specsDir); err == nil {
			for _, e := range entries {
				if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
					continue
				}
				specFile := filepath.Join(specsDir, e.Name(), "spec.md")
				data, err := os.ReadFile(specFile)
				if err != nil {
					return "", 1, fmt.Errorf("missing spec file %s: %w", specFile, err)
				}
				if !strings.Contains(string(data), "## Purpose") || !strings.Contains(string(data), "## Requirements") {
					return "", 1, fmt.Errorf("%s: spec must contain '## Purpose' and '## Requirements' sections", specFile)
				}
			}
		}
		// Run openspec CLI validation with the repo-pinned node_modules/.bin/openspec, else the
		// one on PATH (#205: brownfield repos install it globally); say so when neither exists,
		// so a green check does not read as strict validation (#127).
		bin := filepath.Join(root, "node_modules", ".bin", "openspec")
		if st, err := os.Stat(bin); err != nil || st.IsDir() {
			// LookPath can return a "./openspec" path alongside exec.ErrDot; never run that.
			if bin, err = exec.LookPath("openspec"); err != nil {
				bin = ""
			}
		}
		strictSkipped = bin == ""
		if bin != "" {
			cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(cctx, bin, "validate", "--all", "--strict", "--no-interactive")
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				return string(out), 1, fmt.Errorf("openspec validate failed: %w", err)
			}
			// Name the binary and version that passed, so a real pass never reads like a silent skip (#264).
			version := "version unknown"
			if v, err := exec.CommandContext(cctx, bin, "--version").Output(); err == nil {
				if first := strings.TrimSpace(strings.SplitN(string(v), "\n", 2)[0]); first != "" {
					version = first
				}
			}
			strictOK = bin + ", " + version
		}
	}

	// 2. Scan changes/*/tasks.md for unreadable files (exit 2) or stray Hold: lines (exit 1).
	changes, err := ScanOpenSpecQueue(root)
	if err != nil {
		return "", 2, err
	}
	var out strings.Builder
	misplaced := false
	readCount := 0
	for _, ch := range changes {
		rel := filepath.ToSlash(filepath.Join("openspec", "changes", ch.Name, "tasks.md"))
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			continue
		}
		readCount++
		for _, lineNo := range ch.StrayHolds {
			fmt.Fprintf(&out, "%s:%d: Hold: outside every task; task spec:queue cannot show it. Put it in the task it stops.\n", rel, lineNo)
			misplaced = true
		}
	}
	if misplaced {
		return out.String(), 1, fmt.Errorf("stray Hold: outside task block")
	}
	judgedOff, stale := approvalFindings(root, changes, &out)
	if judgedOff {
		return out.String(), 1, fmt.Errorf("judged approval without hold_my_beer")
	}
	if stale {
		return out.String(), 1, fmt.Errorf("stale or unnamed approval")
	}
	if missingDecisions(changes, &out) {
		return out.String(), 1, fmt.Errorf("missing decisions section")
	}
	tooLong := false
	for _, ch := range changes {
		failed, err := reviewabilityFindings(root, ch, &out)
		if err != nil {
			return out.String(), 2, err
		}
		tooLong = tooLong || failed
		if ch.proposalLines > maxProposalLines {
			fmt.Fprintf(&out, "warning: openspec/changes/%s/proposal.md has %d lines, over the one-page limit of %d; move detail to tasks.md or design.md\n", ch.Name, ch.proposalLines, maxProposalLines)
		}
		if ch.designLines > maxDesignLines {
			fmt.Fprintf(&out, "warning: openspec/changes/%s/design.md has %d lines, over the limit of %d; cut to the decisions the owner must approve\n", ch.Name, ch.designLines, maxDesignLines)
		}
	}
	if tooLong {
		return out.String(), 1, fmt.Errorf("delta Requirement over %d characters", maxRequirementChars)
	}
	if strictSkipped {
		out.WriteString("openspec: strict validation skipped (openspec not found in node_modules/.bin or on PATH; run npm ci at the repository root or install @fission-ai/openspec)\n")
	}
	if strictOK != "" {
		fmt.Fprintf(&out, "openspec: strict ok (%s, %d changes)\n", strictOK, len(changes))
	}
	fmt.Fprintf(&out, "holds: ok (%d tasks.md read)\n", readCount)
	return out.String(), 0, nil
}

// missingDecisions reports each open change whose proposal.md has no decisions bullet, failing on the design
// track (a design.md exists) and warning on the quick track; it returns true when any change fails.
func missingDecisions(changes []OpenSpecChange, out *strings.Builder) bool {
	failed := false
	for _, ch := range changes {
		if !ch.hasProposal || (ch.hasDecisions && len(ch.decisions) > 0) {
			continue
		}
		msg := fmt.Sprintf("openspec/changes/%s/proposal.md: no %q section with a bullet; list in plain words what the owner decides by approving", ch.Name, decisionsHeading)
		if ch.hasDesign {
			fmt.Fprintf(out, "%s (required on the design track)\n", msg)
			failed = true
		} else {
			fmt.Fprintf(out, "warning: %s\n", msg)
		}
	}
	return failed
}

// reviewabilityFindings writes the change's decision-bullet and delta-length findings and reports whether a delta
// Requirement is over the length limit.
func reviewabilityFindings(root string, ch OpenSpecChange, out *strings.Builder) (bool, error) {
	for _, d := range ch.decisions {
		if plainWords(d) < minDecisionWords {
			fmt.Fprintf(out, "warning: openspec/changes/%s/proposal.md: decision %q has fewer than %d plain words; say what changes for the user, not only names or numbers\n", ch.Name, d, minDecisionWords)
		}
	}
	failures, warnings, err := deltaLengthFindings(root, ch.Name)
	if err != nil {
		return false, err
	}
	for _, line := range append(failures, warnings...) {
		out.WriteString(line + "\n")
	}
	return len(failures) > 0, nil
}

// openspecMetadataLine and openspecHeaderLine are OpenSpec's METADATA_LINE and HEADER_LINE
// (dist/core/parsers/requirement-text.js, 1.14.3).
var (
	openspecMetadataLine = regexp.MustCompile(`^\*\*[^*]+\*\*:`)
	openspecHeaderLine   = regexp.MustCompile(`^#{1,6}\s`)
)

// openspecFenceMask marks each line inside a fenced code block, its opening and closing lines included, as
// OpenSpec's buildCodeFenceMask does: three or more backticks or tildes after any indentation open a fence, and
// only a line holding nothing but a run of the same character at least as long closes it.
func openspecFenceMask(lines []string) []bool {
	mask := make([]bool, len(lines))
	var marker byte
	length := 0
	for i, line := range lines {
		trimmed := strings.TrimLeftFunc(line, unicode.IsSpace)
		n := 0
		for n < len(trimmed) && (trimmed[n] == '`' || trimmed[n] == '~') && trimmed[n] == trimmed[0] {
			n++
		}
		if marker == 0 {
			if n >= 3 {
				marker, length, mask[i] = trimmed[0], n, true
			}
			continue
		}
		mask[i] = true
		if n >= length && trimmed[0] == marker && strings.TrimSpace(trimmed[n:]) == "" {
			marker = 0
		}
	}
	return mask
}

// requirementBody returns the Requirement text OpenSpec measures against its length limit, from the lines after
// the `### Requirement:` header, as its extractRequirementBody does: lines up to the first header outside a code
// fence, without blank or fenced lines, and without `**Name**:` metadata lines unless they are the whole body.
func requirementBody(lines []string) string {
	fenced := openspecFenceMask(lines)
	var captured, metadata []string
	for i, line := range lines {
		if fenced[i] {
			continue
		}
		if openspecHeaderLine.MatchString(line) {
			break
		}
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
		case openspecMetadataLine.MatchString(trimmed):
			metadata = append(metadata, trimmed)
		default:
			captured = append(captured, trimmed)
		}
	}
	if len(captured) > 0 {
		return strings.Join(captured, "\n")
	}
	return strings.Join(metadata, "\n")
}

// ParseSpecMarkdown parses a canonical openspec/specs/<name>/spec.md file into Purpose, Requirements, and Scenarios.
func ParseSpecMarkdown(specName, relPath string, data []byte) (OpenSpecSpec, error) {
	spec, _, err := parseSpecBlocks(specName, relPath, data)
	return spec, err
}

// parseSpecBlocks is ParseSpecMarkdown that also returns, for each Requirement, the raw lines after its header up to
// the next Requirement or `## ` section. A heading inside a code fence is text, as it is to OpenSpec.
func parseSpecBlocks(specName, relPath string, data []byte) (OpenSpecSpec, [][]string, error) {
	if !utf8.Valid(data) {
		return OpenSpecSpec{}, nil, fmt.Errorf("cannot read %s: invalid UTF-8", relPath)
	}
	spec := OpenSpecSpec{
		Name: specName,
		Path: relPath,
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	fenced := openspecFenceMask(lines)
	var blocks [][]string
	section := ""
	var purposeLines []string
	var curReq *OpenSpecRequirement
	var curScen *OpenSpecScenario

	flushScenario := func() {
		if curReq != nil && curScen != nil {
			curReq.Scenarios = append(curReq.Scenarios, *curScen)
			curScen = nil
		}
	}
	flushReq := func() {
		flushScenario()
		if curReq != nil {
			curReq.Statement = strings.TrimSpace(curReq.Statement)
			spec.Requirements = append(spec.Requirements, *curReq)
			curReq = nil
		}
	}

	for i, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if !fenced[i] && strings.HasPrefix(trimmed, "## ") {
			flushReq()
			heading := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "## ")))
			switch {
			case strings.HasPrefix(heading, "purpose"):
				section = "purpose"
			case strings.HasPrefix(heading, "requirements"), heading == "added requirements", heading == "modified requirements":
				// A change's spec delta lists Requirements under ADDED/MODIFIED headings (#398).
				section = "requirements"
			default:
				section = heading
			}
			continue
		}
		if section == "purpose" {
			if trimmed != "" {
				purposeLines = append(purposeLines, trimmed)
			}
			continue
		}
		if section != "requirements" {
			continue
		}
		if !fenced[i] && strings.HasPrefix(trimmed, "### ") {
			flushReq()
			blocks = append(blocks, nil)
			reqTitle := strings.TrimSpace(strings.TrimPrefix(trimmed, "### "))
			reqTitle = strings.TrimSpace(strings.TrimPrefix(reqTitle, "Requirement:"))
			curReq = &OpenSpecRequirement{
				ID:   fmt.Sprintf("%s:%d", specName, len(spec.Requirements)+1),
				Name: reqTitle,
				Spec: specName,
			}
			continue
		}
		if curReq != nil {
			blocks[len(blocks)-1] = append(blocks[len(blocks)-1], raw)
		}
		if !fenced[i] && strings.HasPrefix(trimmed, "#### ") && curReq != nil {
			flushScenario()
			scenTitle := strings.TrimSpace(strings.TrimPrefix(trimmed, "#### "))
			scenTitle = strings.TrimSpace(strings.TrimPrefix(scenTitle, "Scenario:"))
			curScen = &OpenSpecScenario{
				Name: scenTitle,
			}
			continue
		}
		if curScen != nil {
			if step, ok := strings.CutPrefix(trimmed, "- "); ok {
				step = strings.ReplaceAll(strings.TrimSpace(step), "**", "")
				curScen.Steps = append(curScen.Steps, step)
			}
			continue
		}
		if curReq != nil && trimmed != "" {
			if curReq.Statement != "" {
				curReq.Statement += " "
			}
			curReq.Statement += trimmed
		}
	}
	flushReq()
	spec.Purpose = strings.Join(purposeLines, " ")
	return spec, blocks, nil
}

// ScanOpenSpecSpecs scans openspec/specs/*/spec.md in deterministic order.
func ScanOpenSpecSpecs(root string) ([]OpenSpecSpec, error) {
	specsDir := filepath.Join(root, "openspec", "specs")
	entries, err := os.ReadDir(specsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read openspec specs: %w", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	var out []OpenSpecSpec
	for _, name := range names {
		rel := filepath.ToSlash(filepath.Join("openspec", "specs", name, "spec.md"))
		abs := filepath.Join(root, filepath.FromSlash(rel))
		data, err := os.ReadFile(abs)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", rel, err)
		}
		sp, err := ParseSpecMarkdown(name, rel, data)
		if err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return out, nil
}

// approvalFindings writes each change's judged-without-opt-in failure, stale approval and unbound warning to out,
// and reports whether any judged line lacks the opt-in and whether any approval is stale or names no approver.
func approvalFindings(root string, changes []OpenSpecChange, out *strings.Builder) (judgedOff, stale bool) {
	holdMyBeer := sync.OnceValue(func() bool {
		policy, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(reviewPolicyFile)))
		return holdMyBeerOn(policy)
	})
	for _, ch := range changes {
		a := ch.Approval
		// A judge's line must never stand in for the owner by accident (#424 D2 A), so without the opt-in it fails
		// even beside a filled Approved-by:.
		if a.JudgedBy != "" && !holdMyBeer() {
			judgedOff = true
			fmt.Fprintf(out, "openspec/changes/%s/proposal.md: judged approval without hold_my_beer (Judged-by: is filled, but %s does not set \"hold_my_beer\": true); remove the line or have the owner approve\n",
				ch.Name, reviewPolicyFile)
		}
		kind, line := "approval", "Approved-by:"
		if a.Judged {
			kind, line = "judged approval", "Judged-by:"
		}
		switch a.State {
		case ApprovalStale:
			stale = true
			changed := "last commit " + a.At
			if a.At == "uncommitted" {
				changed = "uncommitted"
			}
			fmt.Fprintf(out, "openspec/changes/%s/proposal.md: %s sha256:%s is stale; %s changed since (%s); re-approve with sha256:%s\n",
				ch.Name, kind, a.Digest, a.File, changed, a.Current)
		case ApprovalUnbound:
			fmt.Fprintf(out, "warning: openspec/changes/%s/proposal.md: %s unbound (%s has no sha256: digest); re-approve with sha256:%s\n",
				ch.Name, kind, line, a.Current)
		case ApprovalUnnamed:
			stale = true
			fmt.Fprintf(out, "openspec/changes/%s/proposal.md: %s unnamed (%s names no approver); re-approve as %s <name> (<YYYY-MM-DD>) sha256:%s\n",
				ch.Name, kind, line, line, a.Current)
		}
	}
	return judgedOff, stale
}
