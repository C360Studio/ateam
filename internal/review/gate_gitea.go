package review

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// giteaSource reads a Gitea (API v1) repository over HTTPS with forge.go's
// guarded client: no redirects, a byte cap, a token sent only to the
// configured root.
type giteaSource struct {
	cfg  ForgeConfig
	root string
}

const (
	giteaPageSize = 50
	giteaMaxPages = 200
	// Issue comments are one unpaginated response, so list reads get more room
	// than a single evidence object.
	maxGateList = 16 << 20
)

// get reads one Gitea path, retried by gateRetry when no response arrived or
// the answer was 5xx. A 4xx is an answer (upToDate and fileAt read 403 and
// 404), and a body that does not decode is the wrong shape; both are read once.
func (s *giteaSource) get(ctx context.Context, name, path string, out any) (http.Header, error) {
	var h http.Header
	err := gateRetry(ctx, func() error {
		var err error
		h, err = readForgePage(ctx, nil, s.cfg, s.root+path, maxGateList, out)
		return err
	}, giteaTransient)
	if err != nil {
		return nil, fmt.Errorf("the read of %s failed (GET %s): %w", name, path, err)
	}
	return h, nil
}

// giteaTransient says whether a failed read is worth another attempt: a 5xx
// answer, or a request that got no response (*url.Error, timeouts included).
func giteaTransient(err error) bool {
	var status *forgeStatusError
	if errors.As(err, &status) {
		return status.code >= http.StatusInternalServerError
	}
	var noResponse *url.Error
	return errors.As(err, &noResponse)
}

func giteaShape(name, path, what string) error {
	return fmt.Errorf("the read of %s returned something other than what was asked for (GET %s): %s", name, path, what)
}

// giteaTotal says how a list read treats X-Total-Count.
type giteaTotal int

const (
	// totalOptional: a header present is the list's total and is checked.
	totalOptional giteaTotal = iota
	// totalRequired: as totalOptional, and a missing header is unavailable.
	totalRequired
	// totalIgnored: the header is not the total (Gitea 28.2 sets the issue
	// timeline's to the page length), so pages are read until an empty one.
	totalIgnored
)

// giteaList reads every page of a list. It stops on an empty page or, when
// the header is the total, once X-Total-Count entries are in; a count that
// disagrees with the entries read is unavailable.
func giteaList[T any](ctx context.Context, s *giteaSource, name, path string, q url.Values, mode giteaTotal) ([]T, int, error) {
	var all []T
	total := -1
	for page := 1; ; page++ {
		if page > giteaMaxPages {
			return nil, 0, fmt.Errorf("the read of %s stopped at %d pages and may be incomplete", name, giteaMaxPages)
		}
		q.Set("page", strconv.Itoa(page))
		q.Set("limit", strconv.Itoa(giteaPageSize))
		var items []T
		h, err := s.get(ctx, name, path+"?"+q.Encode(), &items)
		if err != nil {
			return nil, 0, err
		}
		// null decodes into a nil slice without error; [] is an empty page.
		if items == nil {
			return nil, 0, giteaShape(name, path, "a page is not a list")
		}
		if v := h.Get("X-Total-Count"); v != "" && mode != totalIgnored {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return nil, 0, giteaShape(name, path, "X-Total-Count "+strconv.Quote(v))
			}
			total = n
		}
		if len(items) == 0 {
			break
		}
		all = append(all, items...)
		if total >= 0 && len(all) >= total {
			break
		}
	}
	if mode == totalRequired && total < 0 {
		return nil, 0, giteaShape(name, path, "no X-Total-Count")
	}
	if total >= 0 && len(all) != total {
		return nil, 0, fmt.Errorf("the read of %s is incomplete: it has %d of %d entries", name, len(all), total)
	}
	return all, total, nil
}

// upToDate maps Gitea branch protection onto the up-to-date rule. The branch
// read (any reader) names the rule in force and shows whether it requires the
// status check; only a repository admin can read the rule's
// block_on_outdated_branch. The job token Gitea Actions provides is not an
// admin token (owner ruling on #143: no extra secrets), so a 403 or 404 on the
// rule leaves the up-to-date setting unverified and the reader-level fields
// decide; any other failure is unavailable, never a pass.
func (s *giteaSource) upToDate(ctx context.Context, out io.Writer, branch string, checks []string) (bool, error) {
	if len(checks) == 0 {
		checks = []string{giteaRequired}
	}
	var b struct {
		Protected         *bool     `json:"protected"`
		Protection        *string   `json:"effective_branch_protection_name"`
		EnableStatusCheck *bool     `json:"enable_status_check"`
		Contexts          *[]string `json:"status_check_contexts"`
	}
	name, path := "the "+branch+" branch", "/branches/"+url.PathEscape(branch)
	if _, err := s.get(ctx, name, path, &b); err != nil {
		return false, err
	}
	if b.Protected == nil || b.Protection == nil || b.EnableStatusCheck == nil || b.Contexts == nil {
		return false, giteaShape(name, path, "protected, effective_branch_protection_name, enable_status_check or status_check_contexts is missing")
	}
	if !*b.Protected {
		fmt.Fprintf(out, "merge-check: no branch protection in force on %s requires %s\n", branch, strings.Join(checks, ", "))
		return false, nil
	}
	// Gitea names the rule in force only to a repository admin; the job token
	// sees protected=true with an empty name, so the reader-level fields decide.
	if *b.Protection == "" {
		lines, ok := giteaProtection(branch, "(hidden from this token)", checks, *b.EnableStatusCheck, *b.Contexts, nil)
		return giteaPrint(out, lines, ok), nil
	}
	name = "branch protection " + *b.Protection
	path = "/branch_protections/" + url.PathEscape(*b.Protection)
	var p struct {
		EnableStatusCheck *bool     `json:"enable_status_check"`
		Contexts          *[]string `json:"status_check_contexts"`
		BlockOutdated     *bool     `json:"block_on_outdated_branch"`
	}
	_, err := s.get(ctx, name, path, &p)
	var status *forgeStatusError
	switch {
	case errors.As(err, &status) && (status.code == http.StatusForbidden || status.code == http.StatusNotFound):
		lines, ok := giteaProtection(branch, *b.Protection, checks, *b.EnableStatusCheck, *b.Contexts, nil)
		return giteaPrint(out, lines, ok), nil
	case err != nil:
		return false, err
	}
	if p.EnableStatusCheck == nil || p.Contexts == nil || p.BlockOutdated == nil {
		return false, giteaShape(name, path, "enable_status_check, status_check_contexts or block_on_outdated_branch is missing")
	}
	lines, ok := giteaProtection(branch, *b.Protection, checks, *p.EnableStatusCheck, *p.Contexts, p.BlockOutdated)
	return giteaPrint(out, lines, ok), nil
}

// giteaPrint prints the rule lines; an Actions annotation goes out as is.
func giteaPrint(out io.Writer, lines []string, ok bool) bool {
	for _, l := range lines {
		if !strings.HasPrefix(l, "::") {
			l = "merge-check: " + l
		}
		fmt.Fprintln(out, l)
	}
	return ok
}

// giteaProtection holds when the rule requires each exact status check in
// checks (owner ruling 1 on #143: no glob) and blocks a merge from a branch
// behind branch, the branch whose rule it is. A nil blockOutdated is a rule only an admin can read: it holds
// on the status checks alone and says so.
func giteaProtection(branch, rule string, checks []string, enabled bool, contexts []string, blockOutdated *bool) ([]string, bool) {
	var missing []string
	for _, c := range checks {
		if !slices.Contains(contexts, c) {
			missing = append(missing, c)
		}
	}
	want := strings.Join(checks, ", ")
	required := enabled && len(missing) == 0
	block := "unverified"
	if blockOutdated != nil {
		block = strconv.FormatBool(*blockOutdated)
	}
	lines := []string{fmt.Sprintf("rule type=branch_protection name=%s context=%s required=%t block_on_outdated_branch=%s", rule, want, required, block)}
	if !required {
		listed, err := json.Marshal(contexts)
		if err != nil {
			listed = []byte("?")
		}
		name := strings.Join(missing, ", ")
		if name == "" {
			name = want
		}
		return append(lines, fmt.Sprintf("no rule in force on %s requires %s; branch protection %s has enable_status_check=%t status_check_contexts=%s", branch, name, rule, enabled, listed)), false
	}
	if blockOutdated == nil {
		// Owner ruling on #143: this passes, and says so in the run summary.
		return append(lines, "rule strict=unverified (branch protection needs a repo-admin token; the job token can see protected, status check and context only)",
			"::warning::the up-to-date rule is unverified: this token cannot read block_on_outdated_branch, so a head behind "+branch+" is not checked here"), true
	}
	if !*blockOutdated {
		return append(lines, fmt.Sprintf("FAIL: branch protection %s requires %s with block_on_outdated_branch=false; a head behind %s could merge", rule, want, branch)), false
	}
	return lines, true
}

func (s *giteaSource) pullRequest(ctx context.Context, pr int) (gatePull, error) {
	name := fmt.Sprintf("pull request #%d for the review check", pr)
	path := fmt.Sprintf("/pulls/%d", pr)
	var p struct {
		Draft        *bool   `json:"draft"`
		ChangedFiles *int    `json:"changed_files"`
		Body         *string `json:"body"`
		Head         struct {
			SHA *string `json:"sha"`
		} `json:"head"`
		Base gateBaseJSON `json:"base"`
		User struct {
			Type *string `json:"type"`
		} `json:"user"`
	}
	if _, err := s.get(ctx, name, path, &p); err != nil {
		return gatePull{}, err
	}
	if p.Draft == nil || p.ChangedFiles == nil || p.Head.SHA == nil || len(*p.Head.SHA) < 7 || p.User.Type == nil || !p.Base.ok() {
		return gatePull{}, giteaShape(name, path, "draft, changed_files, head.sha, base.ref, base.repo.default_branch or user.type is missing")
	}
	body := ""
	if p.Body != nil {
		body = *p.Body
	}
	return gatePull{Bot: *p.User.Type == "Bot", Body: body, Head: *p.Head.SHA, ChangedFiles: *p.ChangedFiles, Base: *p.Base.Ref, Default: *p.Base.Repo.DefaultBranch}, nil
}

func (s *giteaSource) files(ctx context.Context, pr int) ([]gateFile, error) {
	name := fmt.Sprintf("the files of pull request #%d", pr)
	path := fmt.Sprintf("/pulls/%d/files", pr)
	fs, _, err := giteaList[ghFile](ctx, s, name, path, url.Values{}, totalRequired)
	if err != nil {
		return nil, err
	}
	for _, f := range fs {
		if !ghFileOK(f) {
			return nil, giteaShape(name, path, "a file has no filename")
		}
	}
	return ghFiles(fs), nil
}

func (s *giteaSource) commits(ctx context.Context, pr int, pull gatePull) ([]gateCommit, int, error) {
	name := fmt.Sprintf("the commits of pull request #%d", pr)
	path := fmt.Sprintf("/pulls/%d/commits", pr)
	cs, total, err := giteaList[ghCommit](ctx, s, name, path, url.Values{"files": {"false"}, "verification": {"false"}}, totalRequired)
	if err != nil {
		return nil, 0, err
	}
	out := make([]gateCommit, len(cs))
	for i, c := range cs {
		if !ghCommitOK(c) {
			return nil, 0, giteaShape(name, path, "a commit has no sha or a parent has no sha")
		}
		out[i] = c.gate()
	}
	return giteaOldestFirst(out, pull.Head), total, nil
}

// giteaOldestFirst returns the PR's commits oldest first. Gitea lists them as
// git log does, newest first; a list that already ends at head is kept, and
// one that ends at head neither way fails the head check after it.
func giteaOldestFirst(commits []gateCommit, head string) []gateCommit {
	n := len(commits)
	if n > 1 && strings.EqualFold(commits[0].SHA, head) && !strings.EqualFold(commits[n-1].SHA, head) {
		commits = slices.Clone(commits)
		slices.Reverse(commits)
	}
	return commits
}

// comments reads the PR's comments; Gitea returns them in one response.
func (s *giteaSource) comments(ctx context.Context, pr int) ([]string, error) {
	name := fmt.Sprintf("the comments of pull request #%d", pr)
	path := fmt.Sprintf("/issues/%d/comments", pr)
	var cs []struct {
		Body *string `json:"body"`
	}
	if _, err := s.get(ctx, name, path, &cs); err != nil {
		return nil, err
	}
	bodies := make([]string, len(cs))
	for i, c := range cs {
		if c.Body != nil {
			bodies[i] = *c.Body
		}
	}
	return bodies, nil
}

// commit never classifies a Gitea commit (owner ruling 5 on #143).
func (s *giteaSource) commit(context.Context, int, string) (gateCommit, error) {
	return gateCommit{}, errCommitFilesUnproven
}

// labelExists reads the repository's labels; Gitea discards an unknown label
// in an issue filter, so a missing label must never reach that filter.
func (s *giteaSource) labelExists(ctx context.Context, label string) (bool, error) {
	ls, _, err := giteaList[struct {
		Name *string `json:"name"`
	}](ctx, s, "labels", "/labels", url.Values{}, totalOptional)
	if err != nil {
		return false, err
	}
	for _, l := range ls {
		if l.Name == nil {
			return false, giteaShape("labels", "/labels", "a label has no name")
		}
		if *l.Name == label {
			return true, nil
		}
	}
	return false, nil
}

type giteaIssue struct {
	Number      *int            `json:"number"`
	URL         *string         `json:"html_url"`
	Title       string          `json:"title"`
	PullRequest json.RawMessage `json:"pull_request"`
	Labels      []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

func (s *giteaSource) openIssues(ctx context.Context, label string) ([]gateIssue, error) {
	name := "open " + label + " issues"
	q := url.Values{"type": {"issues"}, "state": {"open"}, "labels": {label}}
	is, _, err := giteaList[giteaIssue](ctx, s, name, "/issues", q, totalOptional)
	if err != nil {
		return nil, err
	}
	var out []gateIssue
	for _, i := range is {
		if i.Number == nil || i.URL == nil {
			return nil, giteaShape(name, "/issues", "an issue has no number or html_url")
		}
		if giteaLabelled(i, label) {
			out = append(out, gateIssue{Number: *i.Number, URL: *i.URL, Title: i.Title})
		}
	}
	return out, nil
}

// giteaLabelled filters client side: the label filter is not trusted to have
// been applied, and a pull request is not an issue here.
func giteaLabelled(i giteaIssue, label string) bool {
	if pr := strings.TrimSpace(string(i.PullRequest)); pr != "" && pr != "null" {
		return false
	}
	for _, l := range i.Labels {
		if l.Name == label {
			return true
		}
	}
	return false
}

type giteaTimelineEntry struct {
	RefAction string `json:"ref_action"`
	RefIssue  *struct {
		Number      int             `json:"number"`
		PullRequest json.RawMessage `json:"pull_request"`
		Repository  *struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	} `json:"ref_issue"`
}

// closingRefs reads each open issue's timeline for the closing reference Gitea
// recorded from this pull request (owner ruling 3 on #143); Gitea has no
// closing-references field and the description is not parsed.
func (s *giteaSource) closingRefs(ctx context.Context, pr int, open []gateIssue) ([]string, error) {
	var urls []string
	for _, is := range open {
		name := fmt.Sprintf("the timeline of issue #%d", is.Number)
		path := fmt.Sprintf("/issues/%d/timeline", is.Number)
		entries, _, err := giteaList[giteaTimelineEntry](ctx, s, name, path, url.Values{}, totalIgnored)
		if err != nil {
			return nil, err
		}
		if giteaCloses(entries, pr, s.cfg.Owner+"/"+s.cfg.Repo) {
			urls = append(urls, is.URL)
		}
	}
	return urls, nil
}

// giteaCloses reports a timeline entry in which pull request pr of repo
// closes the issue: ref_action closes (an edited-away reference reads
// neutered), from a pull request, in the same repository.
func giteaCloses(entries []giteaTimelineEntry, pr int, repo string) bool {
	for _, e := range entries {
		ref := e.RefIssue
		if e.RefAction != "closes" || ref == nil || ref.Number != pr || ref.Repository == nil || !strings.EqualFold(ref.Repository.FullName, repo) {
			continue
		}
		if p := strings.TrimSpace(string(ref.PullRequest)); p != "" && p != "null" {
			return true
		}
	}
	return false
}

func (s *giteaSource) fileAt(ctx context.Context, path, ref string) ([]byte, error) {
	name := path + " at " + ref
	segs := strings.Split(path, "/")
	for i, seg := range segs {
		segs[i] = url.PathEscape(seg)
	}
	p := "/contents/" + strings.Join(segs, "/") + "?ref=" + url.QueryEscape(ref)
	var c struct {
		Content  *string `json:"content"`
		Encoding *string `json:"encoding"`
	}
	if _, err := s.get(ctx, name, p, &c); err != nil {
		var status *forgeStatusError
		if errors.As(err, &status) && status.code == http.StatusNotFound {
			return nil, nil
		}
		return nil, err
	}
	b, ok := gateContent(c.Content, c.Encoding)
	if !ok {
		return nil, giteaShape(name, p, "content is not base64 file content")
	}
	return b, nil
}

// headPassed reads the commit statuses at sha; the latest giteaMergeContext
// status by id decides, so the list order Gitea serves does not matter.
func (s *giteaSource) headPassed(ctx context.Context, sha string) (bool, error) {
	name := "the commit statuses at " + sha
	path := "/commits/" + sha + "/statuses"
	type status struct {
		ID      *int64  `json:"id"`
		Context *string `json:"context"`
		Status  *string `json:"status"`
	}
	all, _, err := giteaList[status](ctx, s, name, path, url.Values{}, totalOptional)
	if err != nil {
		return false, err
	}
	var latest *status
	for i, st := range all {
		if st.ID == nil || st.Context == nil || st.Status == nil {
			return false, giteaShape(name, path, "a status has no id, context, or status")
		}
		if *st.Context == giteaMergeContext && (latest == nil || *st.ID > *latest.ID) {
			latest = &all[i]
		}
	}
	return latest != nil && *latest.Status == "success", nil
}
