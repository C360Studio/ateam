package state

import (
	"fmt"
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Reasons NextResult.None carries when no issue is named (#418, design D2, D3, D5; #543 D1 for a scoped next).
const (
	NextNotSynced   = "not synced"
	NextNoOrdered   = "no ordered milestone"
	NextAmbiguous   = "milestone order ambiguous"
	NextCycle       = "milestone order cycle"
	NextDepsUnread  = "dependencies unread"
	NextNoOrder     = "milestone has no order"
	NextNoOpenIssue = "no open issue in milestone"
	// NextNoSuchMilestone and NextMilestoneAmbiguous lead a scoped reason that goes on to name the value (#577).
	NextNoSuchMilestone    = "no such milestone"
	NextMilestoneAmbiguous = "ambiguous milestone"
	nextAllSkippedShape    = "all of %s skipped"
)

// NextResult is the one shared "next" issue computed from the forge cache: the first startable issue in the earliest
// ordered milestone, why each earlier issue was passed over, and the open issues no Order: line places (#418).
type NextResult struct {
	Milestone string     `json:"milestone,omitempty"`
	Number    int        `json:"number,omitempty"`
	Title     string     `json:"title,omitempty"`
	None      string     `json:"none,omitempty"`
	Skipped   []NextSkip `json:"skipped,omitempty"`
	// Unplaced holds open issues with no milestone, or in an ordered milestone but missing from its Order: line.
	Unplaced []int `json:"unplaced,omitempty"`
	// NoOrder names milestones with open issues and no Order: line.
	NoOrder []string `json:"no_order,omitempty"`
}

// NextSkip is one ordered issue passed over and why.
type NextSkip struct {
	Number int    `json:"number"`
	Reason string `json:"reason"`
}

// labelTail is the colon and Markdown emphasis every line label (Order:, After:, Depends on:) accepts, so
// **Order:** reads as After: and Depends on: already did (#610 D1).
const labelTail = `:[*_]*\s*`

var (
	// Order: may close a prose line (the milestone descriptions this convention came from do), so it is matched
	// anywhere, but only when an issue list follows it. The letter class stands in for \b, which would refuse a
	// leading _ of _Order:_.
	orderLineRE = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(order)` + labelTail + `(#\d+(?:\s*(?:->|→|,)\s*#\d+)*)`)
	// After: names a milestone title, which has spaces, so it must own its line: the title never starts on a later
	// line, and a > quote is not the current line (#789).
	afterLineRE = regexp.MustCompile(`(?im)^[ \t*_-]*after:[*_]*[ \t]*(.*?)[ \t]*$`)
	// A Depends on: entry is #n or <owner>/<repo>#n (#784), each ending at its digits, so #5x names #5 and o/r#9x
	// names o/r#9, and text after the digits ends the list (design D2 (a)). Only #n is scheduled. A pasted link is no
	// entry, as before #784, so its line still gets Q2 (design D1 (a)).
	dependsEntry  = `(?:#\d+|[\w.-]+/[\w.-]+#\d+)`
	dependsLineRE = regexp.MustCompile(`(?im)^[\s>*_-]*depends on` + labelTail + `(` + dependsEntry + `(?:\s*,\s*` + dependsEntry + `)*)`)
	// A claim names its issue as #n, <owner>/<repo>#n or the issue's URL (#623 D2).
	claimRE    = regexp.MustCompile(`(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?|addresses):?\s+(?:#(\d+)|([\w.-]+)/([\w.-]+)#(\d+)|(https?://\S*/issues/\d+))\b`)
	issueRefRE = regexp.MustCompile(`#(\d+)`)
)

func issueRefs(s string) []int {
	var out []int
	for _, m := range issueRefRE.FindAllStringSubmatch(s, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// parseOrder returns the issue numbers of a description's counted Order: lines, in order; ok is false without one,
// when one is lossy (an issue reference follows the list on its line: Order: #1 > #2 would otherwise read as #1 alone,
// #610 D2), or when counted lines list different issues (#789 D2).
func parseOrder(desc string) ([]int, bool) {
	lists, lossy := countedOrders(desc)
	if lossy || len(lists) == 0 || orderConflict(lists) {
		return nil, false
	}
	return lists[0], true
}

// countedOrders returns the issue lists of the Order: lines that count (#789 D1): those starting their line (after
// spaces, a list marker or emphasis), else those inside prose; a line quoted with >, after any list marker, never
// counts. A lossy counted line adds no list, since its list is partial, and sets lossy.
func countedOrders(desc string) (lists [][]int, lossy bool) {
	var leading, prose [][]int
	lossyAt := map[bool]bool{}
	for _, m := range orderLineRE.FindAllStringSubmatchIndex(desc, -1) {
		lineStart := strings.LastIndex(desc[:m[2]], "\n") + 1
		prefix := desc[lineStart:m[2]]
		if strings.HasPrefix(strings.TrimLeft(prefix, " \t*_-"), ">") {
			continue
		}
		atStart := strings.Trim(prefix, " \t*_-") == ""
		rest, _, _ := strings.Cut(desc[m[1]:], "\n")
		switch {
		case issueRefRE.MatchString(rest):
			lossyAt[atStart] = true
		case atStart:
			leading = append(leading, issueRefs(desc[m[4]:m[5]]))
		default:
			prose = append(prose, issueRefs(desc[m[4]:m[5]]))
		}
	}
	if len(leading) > 0 || lossyAt[true] {
		return leading, lossyAt[true]
	}
	return prose, lossyAt[false]
}

// orderConflict reports whether counted Order: lists differ.
func orderConflict(lists [][]int) bool {
	return slices.ContainsFunc(lists, func(l []int) bool { return !slices.Equal(l, lists[0]) })
}

// parseAfter returns the milestone title a description's first After: line names, or "".
func parseAfter(desc string) string {
	if titles := afterTitles(desc); len(titles) > 0 {
		return titles[0]
	}
	return ""
}

// afterTitles returns the title every After: line names, skipping a line whose title is blank. The capture may be
// empty, so the label's [*_]* keeps all of its emphasis and **After:** alone is blank, while a title's own leading
// _ or * stays (_Alpha is not Alpha).
func afterTitles(desc string) []string {
	var out []string
	for _, m := range afterLineRE.FindAllStringSubmatch(desc, -1) {
		if t := strings.TrimRight(strings.TrimSpace(m[1]), "."); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// parseDependsOn returns the issues every Depends on: line across texts names as #n, and whether any line also names
// an issue as <owner>/<repo>#n. A qualified entry adds no number, even when it names this repository: it tells
// queue-check a blocker exists whose state ateam does not read, and never makes next wait (#784).
func parseDependsOn(texts ...string) (nums []int, qualified bool) {
	for _, t := range texts {
		for _, m := range dependsLineRE.FindAllStringSubmatch(t, -1) {
			for _, e := range strings.Split(m[1], ",") {
				e = strings.TrimSpace(e)
				if !strings.HasPrefix(e, "#") {
					qualified = true
					continue
				}
				if n, err := strconv.Atoi(e[1:]); err == nil && !slices.Contains(nums, n) {
					nums = append(nums, n)
				}
			}
		}
	}
	return nums, qualified
}

// parseClaims returns the issues a PR body names with a closing keyword or Addresses. prURL is the PR's own web
// URL: an issue URL claims only when its host and repository path are the PR's (http and https alike), and
// <owner>/<repo>#n only when it names the PR's repository, read on the PR's host; bare #n is always local (#623 D2).
// Both URLs are read by their final endpoint, so a subpath or owner that looks like a route still counts (#623 R1).
func parseClaims(body, prURL string) []int {
	base, _ := urlEndpoint(prURL, prEndpointRE)
	var out []int
	for _, m := range claimRE.FindAllStringSubmatch(body, -1) {
		num := m[1]
		switch {
		case m[4] != "":
			if base == "" || !strings.HasSuffix(base, "/"+strings.ToLower(m[2]+"/"+m[3])) {
				continue
			}
			num = m[4]
		case m[5] != "":
			issueBase, n := urlEndpoint(m[5], issueEndpointRE)
			if base == "" || issueBase != base {
				continue
			}
			num = n
		}
		if n, err := strconv.Atoi(num); err == nil && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

var (
	// prEndpointRE and issueEndpointRE match a path's final /pull/<n> (GitHub), /pulls/<n> (Gitea) or /issues/<n>
	// segments; the greedy prefix is the repository path, so an earlier route-like segment stays part of it.
	prEndpointRE    = regexp.MustCompile(`^(.*)/pulls?/\d+/?$`)
	issueEndpointRE = regexp.MustCompile(`^(.*)/issues/(\d+)/?$`)
)

// urlEndpoint returns the lower-cased host and repository path of an http or https URL whose path ends in endpoint,
// including any subpath the forge is served under, and the number the endpoint names; empties when it does not.
func urlEndpoint(raw string, endpoint *regexp.Regexp) (base, num string) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", ""
	}
	m := endpoint.FindStringSubmatch(u.Path)
	if m == nil || m[1] == "" {
		return "", ""
	}
	if len(m) > 2 {
		num = m[2]
	}
	return strings.ToLower(u.Host + m[1]), num
}

// ComputeNext names the next issue from the cached cards of the active forge. It reads only the cache, so the
// session-start hook can show it; it is only as fresh as the last sync.
func (st *State) ComputeNext() NextResult {
	return st.ComputeNextIn("")
}

// ComputeNextIn is ComputeNext scoped to the milestone titled milestone (case-insensitive) or to the one open
// milestone whose title starts with it and a space, ignoring After: lines; an empty milestone is the unscoped queue
// (#543 D1, #577).
func (st *State) ComputeNextIn(milestone string) NextResult {
	if st == nil || (st.Forge.Provider != ForgeGitHub && st.Forge.Provider != ForgeGitea) || st.SyncedAtFor(st.Forge).IsZero() {
		return NextResult{None: NextNotSynced}
	}
	var listed []string
	if snap := st.ForgeMilestones[st.Forge.Provider]; snap != nil {
		for _, m := range snap.Items {
			listed = append(listed, m.Title)
		}
	}
	return computeNextIn(st.Cards, string(st.Forge.Provider), milestone, listed)
}

func computeNext(cards []BoardCard, forge string) NextResult {
	return computeNextIn(cards, forge, "", nil)
}

// computeNextIn walks the queue; listed holds the synced open-milestone titles (closed ones are kept apart, #740), so a named milestone with no open
// issue is still known (#577 D2).
func computeNextIn(cards []BoardCard, forge, milestone string, listed []string) NextResult {
	var res NextResult
	issues := map[int]BoardCard{}
	openNums := map[int]bool{}
	claimedBy := map[int]int{}
	descByMilestone := map[string]string{}
	descFrom := map[string]int{}
	for _, c := range cards {
		if c.Forge != forge || c.Column == "done" {
			continue
		}
		openNums[c.Number] = true
		if c.Type == "pr" {
			for _, n := range c.Claims {
				if prev, ok := claimedBy[n]; !ok || c.Number < prev {
					claimedBy[n] = c.Number
				}
			}
			continue
		}
		issues[c.Number] = c
		// Every card of a milestone carries its description; the lowest-numbered card's copy wins so a sync that
		// raced an edit gives the same answer whatever the card order.
		if c.Milestone != "" {
			if prev, ok := descFrom[c.Milestone]; !ok || c.Number < prev {
				descFrom[c.Milestone] = c.Number
				descByMilestone[c.Milestone] = c.MilestoneDescription
			}
		}
	}

	orders := map[string][]int{}
	var titles []string
	for title := range descByMilestone {
		titles = append(titles, title)
	}
	sort.Strings(titles)
	for _, title := range titles {
		if order, ok := parseOrder(descByMilestone[title]); ok {
			orders[title] = order
		} else {
			res.NoOrder = append(res.NoOrder, title)
		}
	}
	nums := make([]int, 0, len(issues))
	for n := range issues {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for _, n := range nums {
		c := issues[n]
		if c.Milestone == "" {
			res.Unplaced = append(res.Unplaced, n)
		} else if order, ok := orders[c.Milestone]; ok && !slices.Contains(order, n) {
			res.Unplaced = append(res.Unplaced, n)
		}
	}

	if milestone != "" {
		res.Milestone, res.None = scopedMilestone(milestone, titles, listed, orders)
	} else {
		res.Milestone, res.None = earliestMilestone(orders, issues, descByMilestone)
	}
	if res.None != "" {
		return res
	}

	for _, n := range orders[res.Milestone] {
		c, open := issues[n]
		reason := ""
		switch {
		case !open:
			reason = "closed"
		case c.Milestone != res.Milestone:
			reason = "in milestone " + c.Milestone
		case hasLabel(c.Labels, "status:needs-decision"):
			reason = "status:needs-decision"
		case hasLabel(c.Labels, "status:blocked"):
			reason = "status:blocked"
		case claimedBy[n] != 0:
			reason = fmt.Sprintf("claimed by #%d", claimedBy[n])
		case c.CommentsUnread:
			// A dependency in an unread comment would hand out blocked work, so nothing is named (design D5).
			res.None = NextDepsUnread
			return res
		default:
			for _, d := range c.DependsOn {
				if openNums[d] {
					reason = fmt.Sprintf("waits on #%d", d)
					break
				}
			}
		}
		if reason == "" {
			res.Number, res.Title = n, c.Title
			return res
		}
		res.Skipped = append(res.Skipped, NextSkip{Number: n, Reason: reason})
	}
	res.None = fmt.Sprintf(nextAllSkippedShape, res.Milestone)
	return res
}

// earliestMilestone returns the one ordered milestone whose After: names no other unfinished ordered milestone, or
// the reason there is not exactly one (design D2).
func earliestMilestone(orders map[string][]int, issues map[int]BoardCard, descs map[string]string) (string, string) {
	// A milestone whose Order: line has no open issue left is finished and drops out, so one naming it in After:
	// becomes startable.
	var candidates []string
	for title, order := range orders {
		for _, n := range order {
			// An ordered issue moved to another milestone no longer keeps this one unfinished; the walk would skip it.
			if c, ok := issues[n]; ok && c.Milestone == title {
				candidates = append(candidates, title)
				break
			}
		}
	}
	if len(candidates) == 0 {
		return "", NextNoOrdered
	}
	// A milestone a candidate waits on, with open issues and no readable order, would otherwise drop out and let the
	// later one go first; sorting keeps the answer the same whatever the map order (#610 D3).
	sort.Strings(candidates)
	for _, title := range candidates {
		after := parseAfter(descs[title])
		for _, waited := range slices.Sorted(maps.Keys(descs)) {
			if _, ordered := orders[waited]; !ordered && strings.EqualFold(waited, after) {
				return waited, NextNoOrder
			}
		}
	}
	var roots []string
	for _, title := range candidates {
		after := parseAfter(descs[title])
		// A milestone after itself waits forever, so it counts as a loop, not a root.
		waits := slices.ContainsFunc(candidates, func(other string) bool { return strings.EqualFold(other, after) })
		if !waits {
			roots = append(roots, title)
		}
	}
	switch {
	case len(roots) == 0:
		return "", NextCycle
	case len(roots) > 1:
		return "", NextAmbiguous
	}
	return roots[0], ""
}

// scopedMilestone resolves want against the open milestones (titles on open issues, then the synced listing): a
// title equal to it case-insensitively, else the one title starting with it and a space (#577 D1). It returns the
// reason the milestone cannot be walked: none or several match, no open issue carries it, or it has no Order: line.
func scopedMilestone(want string, titles, listed []string, orders map[string][]int) (string, string) {
	// shortcut: an empty open milestone reads as unknown when the milestones read failed, upgrade if a run trips on it
	known := slices.Clone(titles)
	for _, t := range listed {
		if !slices.Contains(known, t) {
			known = append(known, t)
		}
	}
	sort.Strings(known)
	title := ""
	if i := slices.IndexFunc(known, func(t string) bool { return strings.EqualFold(t, want) }); i >= 0 {
		title = known[i]
	} else {
		var matches []string
		for _, t := range known {
			if strings.HasPrefix(strings.ToLower(t), strings.ToLower(want)+" ") { // case ignored, as for the whole title (#623 D7)
				matches = append(matches, t)
			}
		}
		switch len(matches) {
		case 0:
			return "", NextNoSuchMilestone + ": " + want
		case 1:
			title = matches[0]
		default:
			// Titles hold commas, so each is quoted.
			for i, t := range matches {
				matches[i] = strconv.Quote(t)
			}
			return "", NextMilestoneAmbiguous + ": " + want + " matches " + strings.Join(matches, ", ")
		}
	}
	if !slices.Contains(titles, title) {
		return title, NextNoOpenIssue
	}
	if _, ok := orders[title]; !ok {
		return title, NextNoOrder
	}
	return title, ""
}

func hasLabel(labels []string, want string) bool {
	for _, l := range labels {
		if strings.EqualFold(l, want) {
			return true
		}
	}
	return false
}

// Field is the pickup-line value of next=.
func (r NextResult) Field() string {
	if r.Number != 0 {
		return fmt.Sprintf("#%d", r.Number)
	}
	return "none (" + r.None + ")"
}

// Failed reports a result that is an error rather than an empty answer: no sync yet, or an unknown or ambiguous
// milestone, so it never reads as an empty milestone (#577 D3). The CLI exits 1 and MCP returns a tool error on it.
func (r NextResult) Failed() bool {
	return r.None == NextNotSynced || strings.HasPrefix(r.None, NextNoSuchMilestone+":") || strings.HasPrefix(r.None, NextMilestoneAmbiguous+":")
}

// barCells is the width of the plain-text bar ateam usage and ateam state next draw.
const barCells = 20

// Bar draws share (0 to 1) as a plain-text bar, rounded to the nearest cell; a share outside that range fills or
// empties it.
func Bar(share float64) string {
	n := int(math.Round(min(max(share, 0), 1) * barCells))
	return strings.Repeat("█", n) + strings.Repeat("░", barCells-n)
}

// Printable escapes control characters and line separators as a Go string does (a newline reads \n), so forge or
// service text can neither split an output line nor reach the terminal as an escape sequence. Other text is unchanged.
func Printable(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			b.WriteString(strings.Trim(strconv.QuoteRune(r), "'"))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// FormatMilestones renders each open milestone's progress from the active forge's last milestones read. A read that
// never happened, failed, or was of another repository (the forge target changed since) says so, never a zero count
// or that repository's counts (#806).
func (st *State) FormatMilestones() string {
	snap := st.ForgeMilestones[st.Forge.Provider]
	if st.SyncedAtFor(st.Forge).IsZero() {
		snap = nil
	}
	switch {
	case snap == nil:
		return "milestones: unavailable (not read)\n"
	case snap.Unavailable != "":
		return "milestones: unavailable (" + Printable(snap.Unavailable) + ")\n"
	case len(snap.Items) == 0:
		return "milestones: none open\n"
	}
	items := slices.Clone(snap.Items)
	sort.Slice(items, func(i, j int) bool { return items[i].Title < items[j].Title })
	width := 0
	for i := range items {
		items[i].Title = Printable(items[i].Title)
		width = max(width, utf8.RuneCountInString(items[i].Title))
	}
	var b strings.Builder
	b.WriteString("milestones:\n")
	for _, m := range items {
		total, share := m.OpenIssues+m.ClosedIssues, 0.0
		if total > 0 {
			share = float64(m.ClosedIssues) / float64(total)
		}
		fmt.Fprintf(&b, "  %-*s  %s  %d of %d closed\n", width, m.Title, Bar(share), m.ClosedIssues, total)
	}
	return b.String()
}

// Format renders the ateam state next report.
func (r NextResult) Format() string {
	var b strings.Builder
	if r.Milestone != "" {
		fmt.Fprintf(&b, "milestone: %s\n", Printable(r.Milestone))
	}
	if r.Number != 0 {
		fmt.Fprintf(&b, "next: #%d %s\n", r.Number, Printable(r.Title))
	} else {
		fmt.Fprintf(&b, "next: none (%s)\n", Printable(r.None))
	}
	for _, s := range r.Skipped {
		fmt.Fprintf(&b, "skipped: #%d %s\n", s.Number, Printable(s.Reason))
	}
	if len(r.Unplaced) > 0 {
		parts := make([]string, len(r.Unplaced))
		for i, n := range r.Unplaced {
			parts[i] = "#" + strconv.Itoa(n)
		}
		fmt.Fprintf(&b, "unplaced: %s\n", strings.Join(parts, " "))
	}
	for _, m := range r.NoOrder {
		fmt.Fprintf(&b, "no order: %s\n", Printable(m))
	}
	return b.String()
}
