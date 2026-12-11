package state

import (
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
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
	orderLineRE = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])order` + labelTail + `(#\d+(?:\s*(?:->|→|,)\s*#\d+)*)`)
	// After: names a milestone title, which has spaces, so it must own its line.
	afterLineRE = regexp.MustCompile(`(?im)^[\s>*_-]*after` + labelTail + `(.+?)\s*$`)
	// A Depends on: entry is #n, <owner>/<repo>#n or an issue URL (#784); only #n is scheduled. A qualified or URL
	// entry runs to the next comma or space, so a fragment, query or trailing slash cannot end the list before a
	// following #n (#790 R1); parseDependsOn then decides whether it names an issue.
	dependsEntry   = `(?:#\d+|[\w.-]+/[\w.-]+#\d+[^\s,]*|https?://[^\s,]+)`
	qualifiedRefRE = regexp.MustCompile(`^[\w.-]+/[\w.-]+#\d+$`)
	dependsLineRE  = regexp.MustCompile(`(?im)^[\s>*_-]*depends on` + labelTail + `(` + dependsEntry + `(?:\s*,\s*` + dependsEntry + `)*)`)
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

// parseOrder returns the issue numbers of a description's first Order: line, in order; ok is false without one, or
// when an issue reference follows the list on its line: Order: #1 > #2 would otherwise read as #1 alone (#610 D2).
func parseOrder(desc string) ([]int, bool) {
	m := orderLineRE.FindStringSubmatchIndex(desc)
	if m == nil {
		return nil, false
	}
	rest, _, _ := strings.Cut(desc[m[1]:], "\n")
	if issueRefRE.MatchString(rest) {
		return nil, false
	}
	return issueRefs(desc[m[2]:m[3]]), true
}

// parseAfter returns the milestone title a description's first After: line names, or "".
func parseAfter(desc string) string {
	m := afterLineRE.FindStringSubmatch(desc)
	if m == nil {
		return ""
	}
	return strings.TrimRight(m[1], ".")
}

// parseDependsOn returns the issues every Depends on: line across texts names as #n, and whether any line also names
// an issue as <owner>/<repo>#n or by URL. A qualified entry adds no number, even when it names this repository: it
// tells queue-check a blocker exists whose state ateam does not read, and never makes next wait (#784). ownURL is the
// issue's own web URL, which gives its forge's host and mount path for isIssueURL.
func parseDependsOn(ownURL string, texts ...string) (nums []int, qualified bool) {
	for _, t := range texts {
		for _, m := range dependsLineRE.FindAllStringSubmatch(t, -1) {
			for _, e := range strings.Split(m[1], ",") {
				e = strings.TrimSpace(e)
				if !strings.HasPrefix(e, "#") {
					// Sentence punctuation after the entry is not part of it: "Depends on: o/r#9." names o/r#9.
					e = strings.TrimRight(e, ".;:!?)]")
					if isIssueURL(e, ownURL) || qualifiedRefRE.MatchString(e) {
						qualified = true
					}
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

// repoRouteSegments are the path words GitHub and Gitea use right after <owner>/<repo> for files, commits and other
// views, plus GitLab's "-" separator.
var repoRouteSegments = map[string]bool{
	"-": true, "blame": true, "blob": true, "commit": true, "commits": true, "compare": true, "edit": true,
	"issues": true, "media": true, "pull": true, "pulls": true, "raw": true, "releases": true, "src": true,
	"tree": true, "wiki": true,
}

// isIssueURL reports whether raw is an http(s) issue page, <root>/<owner>/<repo>/issues/<n> with n in decimal digits
// and an optional trailing slash, query or fragment (#790 R1-R3). The root is empty on github.com and, on ownURL's
// host, ownURL's mount path; there the path must match exactly, so any owner or repository name counts. On another
// host the mount is unknown: a route word marks a file view such as <owner>/<repo>/src/branch/main/issues/9 only
// where it could follow an owner and repository, at the third segment or later, so a mount like /wiki, an owner
// named tree or a repository named raw still count.
func isIssueURL(raw, ownURL string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false
	}
	segs := pathSegments(u.Path)
	n := len(segs)
	if n < 4 || segs[n-2] != "issues" || !decimal(segs[n-1]) || slices.Contains(segs, "") {
		return false
	}
	host := strings.ToLower(u.Host)
	if host == "github.com" || host == "www.github.com" {
		return n == 4
	}
	if own, err := url.Parse(ownURL); err == nil && strings.EqualFold(own.Host, u.Host) && len(pathSegments(own.Path)) >= 4 {
		ownSegs := pathSegments(own.Path)
		mount := ownSegs[:len(ownSegs)-4]
		return n == len(mount)+4 && slices.EqualFunc(mount, segs[:len(mount)], strings.EqualFold)
	}
	for _, s := range segs[2 : n-2] {
		if repoRouteSegments[strings.ToLower(s)] {
			return false
		}
	}
	return true
}

func pathSegments(p string) []string {
	return strings.Split(strings.TrimPrefix(strings.TrimSuffix(p, "/"), "/"), "/")
}

// decimal reports whether s is one or more ASCII digits; strconv.Atoi would also take a sign (#790 R3).
func decimal(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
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

// Format renders the ateam state next report.
func (r NextResult) Format() string {
	var b strings.Builder
	if r.Milestone != "" {
		fmt.Fprintf(&b, "milestone: %s\n", r.Milestone)
	}
	if r.Number != 0 {
		fmt.Fprintf(&b, "next: #%d %s\n", r.Number, r.Title)
	} else {
		fmt.Fprintf(&b, "next: none (%s)\n", r.None)
	}
	for _, s := range r.Skipped {
		fmt.Fprintf(&b, "skipped: #%d %s\n", s.Number, s.Reason)
	}
	if len(r.Unplaced) > 0 {
		parts := make([]string, len(r.Unplaced))
		for i, n := range r.Unplaced {
			parts[i] = "#" + strconv.Itoa(n)
		}
		fmt.Fprintf(&b, "unplaced: %s\n", strings.Join(parts, " "))
	}
	for _, m := range r.NoOrder {
		fmt.Fprintf(&b, "no order: %s\n", m)
	}
	return b.String()
}
