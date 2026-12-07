package review

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMain keeps gateRetry's attempts and drops its waits, so a test that
// serves a failing read still sees every attempt without sleeping a minute.
func TestMain(m *testing.M) {
	gateRetryWaits = []time.Duration{0, 0, 0}
	os.Exit(m.Run())
}

// gateWorld is one pull request and its repository, described once and served
// by both forges, so a scenario expects the same lines from either.
type gateWorld struct {
	draft, bot bool
	// event, when set, is GITHUB_EVENT_NAME inside Actions (#402).
	event    string
	body     string
	files    []string
	commits  []worldCommit // oldest first; the last is head
	comments []string
	labels   []string
	issues   []worldIssue // open issues
	// required: main requires the Required check; strict: and the up-to-date setting.
	required, strict bool
	// checks and giteaChecks are GateOptions.Checks on each forge; ghContexts
	// overrides the contexts the GitHub rule requires when required is set.
	checks, giteaChecks []string
	ghContexts          []string
	// giteaContexts overrides the status checks Gitea's protection lists;
	// giteaChecksOff turns its status checks off.
	giteaContexts    []string
	giteaChecksOff   bool
	giteaUnprotected bool
	giteaRuleHidden  bool
	// giteaOldestFirst serves Gitea's commit list oldest first instead of as git log does.
	giteaOldestFirst bool
	// giteaStatus answers a Gitea path with an HTTP status instead.
	giteaStatus map[string]int
	// giteaNull answers these Gitea list paths with the JSON literal null.
	giteaNull []string
	// giteaTotalSkew adds to the X-Total-Count Gitea sends for a list path.
	giteaTotalSkew map[string]int
	// ghNull answers these gh argv with the JSON literal null.
	ghNull []string
	// base and defaultBranch are the pull request's base branch and the
	// repository's default branch; empty means main (#604, #603).
	base, defaultBranch string
	// pullBase, when set, replaces the pull request's base object on both
	// forges; omitBase removes the key (R1 on #626).
	pullBase any
	omitBase bool
	// proposals serves file content at head; proposalsMissing answers 404.
	// GitHub fails a read of any other path; Gitea answers it 404.
	proposals        map[string]string
	proposalsMissing []string
	// awaiting runs the awaiting probe (GateOptions.Awaiting, #262) instead.
	awaiting bool
	// ghFail and giteaFail answer a gh argv or Gitea path with HTTP 500 that
	// many times before its real answer (#441); calls, when non-nil, gets the
	// number of times each was read.
	ghFail, giteaFail map[string]int
	calls             map[string]int
	// headChecks are job results at head: GitHub check runs, Gitea commit
	// statuses with the context "Merge check / <name> (pull_request)".
	headChecks []worldCheck
	// policy, when set, is the review policy file's content (#467).
	policy string
	// eventHead is GateOptions.Head, the event's head commit (#593).
	eventHead string
}

// basePayload sets the pull request's base as w asks.
func (w gateWorld) basePayload(pull map[string]any, base, def string) map[string]any {
	switch {
	case w.omitBase:
	case w.pullBase != nil:
		pull["base"] = w.pullBase
	default:
		pull["base"] = map[string]any{"ref": base, "repo": map[string]any{"default_branch": def}}
	}
	return pull
}

// branches returns the base and default branch the fakes serve, main when unset.
func (w gateWorld) branches() (base, def string) {
	base, def = cmp.Or(w.base, "main"), cmp.Or(w.defaultBranch, "main")
	return base, def
}

// worldPolicy writes w.policy and returns its path, or a missing file's path.
func worldPolicy(t *testing.T, w gateWorld) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "review-policy.json")
	if w.policy != "" {
		if err := os.WriteFile(path, []byte(w.policy), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

// worldCheck is one job result; an empty conclusion is still running.
type worldCheck struct {
	id               int
	name, conclusion string
}

type worldCommit struct {
	sha, message string
	parents      []string
	files        []string
}

type worldIssue struct {
	number   int
	flake    bool
	closedBy []int // pull requests whose closing reference stands
	neutered []int // pull requests whose closing reference was edited away
	noise    int   // timeline entries before the references
	pr       bool  // a pull request carrying the label (Gitea's issue list may return it)
}

const (
	gatePR       = 12
	gateOwner    = "acme"
	gateRepo     = "widgets"
	gateToken    = "test-token"
	gateHTMLRoot = "https://gitea.example.test/acme/widgets"
	shaBase      = "03121ae8066ec58a2ecc5a95c38c4447389eb0a3"
	shaA         = "99d19a4cfa55e59c62dd49f79bd420e653675767"
	shaContent   = "7413d0c05c25db0e9143f7a466a64954855aa979"
	shaMerge     = "0209eb7f6ebaf44e2dd87c401d61a7a48763799b"
	shaMainTip   = "dc854c651fbf82695f4d552badc36340e2f7c472"
	shaArchive   = "5e0a7c2b9d14f3e6a8b0c1d2e3f405162738495a"
	implRevCodex = "implemented-by: claude (opus)\nreviewed-by: codex (gpt-6)\n"
)

// giteaMergeCheck is the Gitea context of merge-check.yml's job (#255).
const giteaMergeCheck = "Merge check / Merge check (pull_request)"

func issueURL(n int) string { return fmt.Sprintf("%s/issues/%d", gateHTMLRoot, n) }

func healthyWorld() gateWorld {
	return gateWorld{
		body:     implRevCodex,
		files:    []string{"docs/a.md", "scripts/x.sh"},
		commits:  []worldCommit{{sha: shaA, message: "feat: add script", parents: []string{shaBase}, files: []string{"docs/a.md", "scripts/x.sh"}}},
		comments: []string{"reviewed-by: codex\nReviewed at " + shaA[:7] + "\nVerdict: APPROVE"},
		labels:   []string{"bug", "class:flake"},
		required: true,
		strict:   true,
	}
}

func worldFiles(names []string) []map[string]any {
	out := make([]map[string]any, len(names))
	for i, n := range names {
		out[i] = map[string]any{"filename": n, "status": "modified", "additions": 1, "deletions": 0}
	}
	return out
}

func worldCommitJSON(c worldCommit) map[string]any {
	parents := make([]map[string]any, len(c.parents))
	for i, p := range c.parents {
		parents[i] = map[string]any{"sha": p}
	}
	return map[string]any{"sha": c.sha, "commit": map[string]any{"message": c.message}, "parents": parents}
}

// fakeGH answers each argv from a file pair written by the test.
const fakeGHScript = `#!/bin/sh
for f in "$FAKE_GH_DIR"/*.argv; do
  if [ "$(cat "$f")" = "$*" ]; then
    echo >> "${f%.argv}.calls"
    if [ -f "${f%.argv}.fails" ] && [ "$(cat "${f%.argv}.fails")" -gt 0 ]; then
      echo $(($(cat "${f%.argv}.fails") - 1)) > "${f%.argv}.fails"
      echo "gh: Server Error: Sorry, this diff is temporarily unavailable due to heavy server load. (HTTP 500)" >&2; exit 1
    fi
    if [ -f "${f%.argv}.err" ]; then cat "${f%.argv}.err" >&2; exit 1; fi
    cat "${f%.argv}.out"; exit 0
  fi
done
echo "fake gh: unexpected call: $*" >&2
exit 3
`

// runGitHub runs Gate against a fake gh serving w as GitHub would.
func runGitHub(t *testing.T, w gateWorld) (int, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fakeGHScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GH_DIR", dir)
	answers := map[string][]byte{}
	rule := map[string]any{"type": "deletion", "ruleset_id": 7}
	if w.required {
		listed := []map[string]any{{"context": "Required"}}
		if w.ghContexts != nil {
			listed = nil
			for _, c := range w.ghContexts {
				listed = append(listed, map[string]any{"context": c})
			}
		}
		rule = map[string]any{"type": "required_status_checks", "ruleset_id": 7, "parameters": map[string]any{
			"strict_required_status_checks_policy": w.strict, "required_status_checks": listed}}
	}
	base, def := w.branches()
	answers["api repos/{owner}/{repo}/rules/branches/"+def] = mustJSON(t, []any{rule})
	answers["api repos/{owner}/{repo}/rulesets/7"] = []byte(`{"enforcement":"active"}`)
	userType := "User"
	if w.bot {
		userType = "Bot"
	}
	head := w.commits[len(w.commits)-1].sha
	answers[fmt.Sprintf("api repos/{owner}/{repo}/pulls/%d", gatePR)] = mustJSON(t, w.basePayload(map[string]any{
		"draft": w.draft, "changed_files": len(w.files), "commits": len(w.commits), "body": w.body,
		"head": map[string]any{"sha": head}, "user": map[string]any{"type": userType}}, base, def))
	answers[fmt.Sprintf("api --paginate repos/{owner}/{repo}/pulls/%d/files?per_page=100", gatePR)] = mustJSON(t, worldFiles(w.files))
	commits := []map[string]any{}
	for _, c := range w.commits {
		commits = append(commits, worldCommitJSON(c))
		detail := worldCommitJSON(c)
		detail["files"] = worldFiles(c.files)
		answers["api --paginate repos/{owner}/{repo}/commits/"+c.sha+"?per_page=100"] = mustJSON(t, detail)
	}
	answers[fmt.Sprintf("api --paginate repos/{owner}/{repo}/pulls/%d/commits?per_page=100", gatePR)] = mustJSON(t, commits)
	comments := []map[string]any{}
	for _, b := range w.comments {
		comments = append(comments, map[string]any{"body": b})
	}
	answers[fmt.Sprintf("api --paginate repos/{owner}/{repo}/issues/%d/comments?per_page=100", gatePR)] = mustJSON(t, comments)
	labels := []map[string]any{}
	for _, l := range w.labels {
		labels = append(labels, map[string]any{"name": l})
	}
	answers["label list --json name --limit 100"] = mustJSON(t, labels)
	runs := []map[string]any{}
	for _, c := range w.headChecks {
		status, conclusion := "completed", any(c.conclusion)
		if c.conclusion == "" {
			status, conclusion = "in_progress", nil
		}
		runs = append(runs, map[string]any{"id": c.id, "name": c.name, "status": status, "conclusion": conclusion})
	}
	answers["api --paginate repos/{owner}/{repo}/commits/"+head+"/check-runs?check_name=Merge%20check&per_page=100"] = mustJSON(t, map[string]any{"total_count": len(runs), "check_runs": runs})
	issues, refs := []map[string]any{}, []map[string]any{}
	for _, is := range w.issues {
		if is.flake && !is.pr {
			issues = append(issues, map[string]any{"number": is.number, "url": issueURL(is.number), "title": "flaky"})
		}
		if slices.Contains(is.closedBy, gatePR) {
			refs = append(refs, map[string]any{"number": is.number, "url": issueURL(is.number)})
		}
	}
	answers["issue list --label class:flake --state open --json number,url,title --limit 100"] = mustJSON(t, issues)
	answers[fmt.Sprintf("pr view %d --json closingIssuesReferences", gatePR)] = mustJSON(t, map[string]any{"closingIssuesReferences": refs})
	contents := func(path string) string { return "api repos/{owner}/{repo}/contents/" + path + "?ref=" + head }
	for path, body := range w.proposals {
		answers[contents(path)] = mustJSON(t, map[string]any{"type": "file", "encoding": "base64", "content": base64.StdEncoding.EncodeToString([]byte(body))})
	}
	errs := map[string]string{}
	for _, path := range w.proposalsMissing {
		answers[contents(path)] = nil
		errs[contents(path)] = "gh: Not Found (HTTP 404)"
	}
	for _, argv := range w.ghNull {
		if _, ok := answers[argv]; !ok {
			t.Fatalf("ghNull names no read: %s", argv)
		}
		answers[argv] = []byte("null")
	}
	bases := writeGHAnswers(t, dir, w, answers, errs)
	var out bytes.Buffer
	code := Gate(context.Background(), &out, ForgeConfig{Provider: "github"}, GateOptions{PR: strconv.Itoa(gatePR), PolicyPath: worldPolicy(t, w), Checks: w.checks, Awaiting: w.awaiting, Actions: w.event != "", Event: w.event, Head: w.eventHead})
	if w.calls != nil {
		for argv, base := range bases {
			if b, err := os.ReadFile(base + ".calls"); err == nil {
				w.calls[argv] = len(b)
			}
		}
	}
	return code, out.String()
}

// writeGHAnswers writes each argv's answer for fakeGHScript, with its error
// text and the number of HTTP 500s before it (w.ghFail), and returns each
// argv's file base so the caller can read its .calls.
func writeGHAnswers(t *testing.T, dir string, w gateWorld, answers map[string][]byte, errs map[string]string) map[string]string {
	t.Helper()
	for argv := range w.ghFail {
		if _, ok := answers[argv]; !ok {
			t.Fatalf("ghFail names no read: %s", argv)
		}
	}
	i := 0
	bases := map[string]string{}
	for argv, out := range answers {
		i++
		base := filepath.Join(dir, strconv.Itoa(i))
		bases[argv] = base
		if n, ok := w.ghFail[argv]; ok {
			if err := os.WriteFile(base+".fails", []byte(strconv.Itoa(n)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(base+".argv", []byte(argv), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(base+".out", out, 0o644); err != nil {
			t.Fatal(err)
		}
		if e, ok := errs[argv]; ok {
			if err := os.WriteFile(base+".err", []byte(e), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return bases
}

// giteaServer serves w as Gitea v1 does: lists paginated with X-Total-Count,
// PR commits newest first, comments in one response, the issue label filter
// not trusted (every open issue is returned), closing references only on the
// referenced issue's timeline.
func giteaServer(t *testing.T, w gateWorld) *httptest.Server {
	t.Helper()
	prefix := "/api/v1/repos/" + gateOwner + "/" + gateRepo
	contexts := w.giteaContexts
	if contexts == nil {
		contexts = []string{"CI / Verify (pull_request)"}
		if w.required {
			contexts = append(contexts, giteaRequired)
		}
	}
	userType := "User"
	if w.bot {
		userType = "Bot"
	}
	commits := make([]any, 0, len(w.commits))
	for _, c := range w.commits {
		commits = append(commits, worldCommitJSON(c))
	}
	if !w.giteaOldestFirst {
		slices.Reverse(commits)
	}
	var files, comments, labels, issues []any
	for _, f := range worldFiles(w.files) {
		files = append(files, f)
	}
	for _, b := range w.comments {
		comments = append(comments, map[string]any{"body": b})
	}
	for _, l := range w.labels {
		labels = append(labels, map[string]any{"name": l})
	}
	timelines := map[string][]any{}
	for _, is := range w.issues {
		ls := []any{map[string]any{"name": "bug"}}
		if is.flake {
			ls = append(ls, map[string]any{"name": "class:flake"})
		}
		var prMeta any
		if is.pr {
			prMeta = map[string]any{"merged": false}
		}
		issues = append(issues, map[string]any{"number": is.number, "html_url": issueURL(is.number), "title": "flaky", "labels": ls, "pull_request": prMeta})
		entries := []any{map[string]any{"type": "comment", "ref_action": "", "ref_issue": nil}}
		for range is.noise {
			entries = append(entries, map[string]any{"type": "label", "ref_action": "", "ref_issue": nil})
		}
		ref := func(action string, pr int, repo string) map[string]any {
			return map[string]any{"type": "pull_ref", "ref_action": action, "ref_issue": map[string]any{
				"number": pr, "pull_request": map[string]any{"merged": false}, "repository": map[string]any{"full_name": repo}}}
		}
		for _, pr := range is.closedBy {
			entries = append(entries, ref("closes", pr, gateOwner+"/"+gateRepo))
		}
		for _, pr := range is.neutered {
			entries = append(entries, ref("neutered", pr, gateOwner+"/"+gateRepo))
		}
		// The same number closing it from another repository never counts.
		entries = append(entries, ref("closes", gatePR, "someone/fork"))
		timelines[fmt.Sprintf("/issues/%d/timeline", is.number)] = entries
	}
	lists := map[string][]any{
		fmt.Sprintf("/pulls/%d/files", gatePR):   files,
		fmt.Sprintf("/pulls/%d/commits", gatePR): commits,
		"/labels":                                labels,
		"/issues":                                issues,
	}
	for p, e := range timelines {
		lists[p] = e
	}
	statuses := []any{}
	for _, c := range w.headChecks {
		state := c.conclusion
		if state == "" {
			state = "pending"
		}
		statuses = append(statuses, map[string]any{"id": c.id, "context": "Merge check / " + c.name + " (pull_request)", "status": state})
	}
	lists["/commits/"+w.commits[len(w.commits)-1].sha+"/statuses"] = statuses
	base, def := w.branches()
	ruleName := def
	if w.giteaRuleHidden {
		ruleName = ""
	}
	objects := map[string]any{
		"/branches/" + def: map[string]any{"name": def, "protected": !w.giteaUnprotected, "effective_branch_protection_name": ruleName,
			"enable_status_check": !w.giteaChecksOff, "status_check_contexts": contexts},
		"/branch_protections/" + def: map[string]any{"rule_name": def, "enable_status_check": !w.giteaChecksOff, "status_check_contexts": contexts, "block_on_outdated_branch": w.strict},
		fmt.Sprintf("/pulls/%d", gatePR): w.basePayload(map[string]any{"draft": w.draft, "changed_files": len(w.files), "body": w.body,
			"head": map[string]any{"sha": w.commits[len(w.commits)-1].sha}, "user": map[string]any{"type": userType}}, base, def),
		fmt.Sprintf("/issues/%d/comments", gatePR): comments,
	}
	for path, body := range w.proposals {
		objects["/contents/"+path] = map[string]any{"type": "file", "encoding": "base64", "content": base64.StdEncoding.EncodeToString([]byte(body))}
	}
	var mu sync.Mutex
	fails := maps.Clone(w.giteaFail)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token "+gateToken {
			http.Error(rw, "unauthorized", http.StatusUnauthorized)
			return
		}
		path, ok := strings.CutPrefix(r.URL.Path, prefix)
		if !ok {
			http.NotFound(rw, r)
			return
		}
		mu.Lock()
		if w.calls != nil {
			w.calls[path]++
		}
		fail := fails[path] > 0
		if fail {
			fails[path]--
		}
		mu.Unlock()
		if fail {
			http.Error(rw, "temporarily unavailable", http.StatusInternalServerError)
			return
		}
		if status := w.giteaStatus[path]; status != 0 {
			http.Error(rw, "forbidden", status)
			return
		}
		if strings.HasPrefix(path, "/contents/") && r.URL.Query().Get("ref") != w.commits[len(w.commits)-1].sha {
			http.Error(rw, "contents read not at head", http.StatusBadRequest)
			return
		}
		if obj, ok := objects[path]; ok {
			if err := json.NewEncoder(rw).Encode(obj); err != nil {
				t.Errorf("fake gitea: write %s: %v", path, err)
			}
			return
		}
		items, ok := lists[path]
		if !ok {
			http.NotFound(rw, r)
			return
		}
		if slices.Contains(w.giteaNull, path) {
			rw.Header().Set("X-Total-Count", strconv.Itoa(len(items)))
			fmt.Fprint(rw, "null")
			return
		}
		if path == fmt.Sprintf("/pulls/%d/commits", gatePR) && (r.URL.Query().Get("files") != "false" || r.URL.Query().Get("verification") != "false") {
			http.Error(rw, "commit list asked for files or verification", http.StatusBadRequest)
			return
		}
		// Gitea reads a missing or invalid page as 1 and caps limit at 50.
		page, limit := queryInt(r, "page", 1), min(queryInt(r, "limit", 50), 50)
		start := min((page-1)*limit, len(items))
		pageItems := items[start:min(start+limit, len(items))]
		total := len(items) + w.giteaTotalSkew[path]
		if strings.HasSuffix(path, "/timeline") {
			// Gitea 28.2 sets the timeline's X-Total-Count to the page length.
			total = len(pageItems)
		}
		rw.Header().Set("X-Total-Count", strconv.Itoa(total))
		if err := json.NewEncoder(rw).Encode(append([]any{}, pageItems...)); err != nil {
			t.Errorf("fake gitea: write %s: %v", path, err)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func queryInt(r *http.Request, key string, def int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || n < 1 {
		return def
	}
	return n
}

func runGitea(t *testing.T, w gateWorld) (int, string) {
	t.Helper()
	srv := giteaServer(t, w)
	var out bytes.Buffer
	cfg := ForgeConfig{Provider: "gitea", BaseURL: srv.URL, Owner: gateOwner, Repo: gateRepo, Token: gateToken}
	code := Gate(context.Background(), &out, cfg, GateOptions{PR: strconv.Itoa(gatePR), PolicyPath: worldPolicy(t, w), Checks: w.giteaChecks, Awaiting: w.awaiting, Actions: w.event != "", Event: w.event, Head: w.eventHead})
	// Messages name API paths, never the forge host (owner ruling 6 on #143).
	if host := strings.TrimPrefix(srv.URL, "http://"); strings.Contains(out.String(), host) {
		t.Errorf("gitea output names the forge host %s\n%s", host, out.String())
	}
	return code, out.String()
}

type forgeWant struct {
	code  int
	lines []string
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge check runs on pull-request state events
func TestGateAwaiting(t *testing.T) {
	// #262, #359: the probe answers awaiting=true for a code pull request with
	// no reviewed-by: line unless a successful Merge check stands at its head,
	// the same on both forges; a review record no longer decides.
	approve := "reviewed-by: codex\nReviewed at " + shaA[:7] + "\nVerdict: APPROVE"
	reject := "reviewed-by: codex\nReviewed at " + shaA[:7] + "\nVerdict: REQUEST CHANGES"
	pass := []worldCheck{{1, "Merge check", "success"}}
	for _, tc := range []struct {
		name  string
		world func(w *gateWorld)
		want  bool
		line  string
	}{
		{"code, no line, no record", func(w *gateWorld) { w.body, w.comments = "implemented-by: claude (opus)\n", nil }, true, "awaiting its review"},
		{"code, line present", func(w *gateWorld) { w.comments = nil }, false, "has a reviewed-by: line"},
		{"code, CRLF line present", func(w *gateWorld) {
			w.body, w.comments = "implemented-by: claude (opus)\r\nreviewed-by: codex (gpt-6)\r\n", nil
		}, false, "has a reviewed-by: line"},
		{"approving record at the head, line not yet written", func(w *gateWorld) { w.body, w.comments = "", []string{approve} }, true, "awaiting its review"},
		{"record at an older head, no line", func(w *gateWorld) {
			w.commits = append(w.commits, worldCommit{sha: shaContent, message: "fix: after review", parents: []string{shaA}, files: []string{"scripts/x.sh"}})
			w.body, w.comments = "", []string{reject}
		}, true, "awaiting its review"},
		{"line removed after a pass at the head", func(w *gateWorld) { w.body, w.comments, w.headChecks = "", []string{approve}, pass }, false, "a successful merge check stands at head " + shaA},
		{"rejecting record after a pass, no line", func(w *gateWorld) {
			w.body, w.comments, w.headChecks = "", []string{approve, reject}, pass
		}, false, "a successful merge check stands"},
		{"failed merge check at the head, no line", func(w *gateWorld) {
			w.body, w.headChecks = "", []worldCheck{{1, "Merge check", "failure"}}
		}, true, "awaiting its review"},
		{"merge check running at the head, no line", func(w *gateWorld) { w.body, w.headChecks = "", []worldCheck{{1, "Merge check", ""}} }, true, "awaiting its review"},
		{"a later failure replaces an earlier pass", func(w *gateWorld) {
			w.body, w.headChecks = "", []worldCheck{{9, "Merge check", "failure"}, {3, "Merge check", "success"}}
		}, true, "awaiting its review"},
		{"a later pass replaces an earlier failure", func(w *gateWorld) {
			w.body, w.headChecks = "", []worldCheck{{3, "Merge check", "failure"}, {9, "Merge check", "success"}}
		}, false, "a successful merge check stands"},
		{"only the probe and a renamed skip passed, no line", func(w *gateWorld) {
			w.body, w.headChecks = "", []worldCheck{{5, "Merge check probe", "success"}, {6, "Merge check (awaiting review record, skipped)", "success"}}
		}, true, "awaiting its review"},
		{"handoff comment only, no line", func(w *gateWorld) { w.body, w.comments = "", []string{"Goal: PR ready; awaits a Codex review record"} }, true, "awaiting its review"},
		{"documents only, no line, no record", func(w *gateWorld) { w.body, w.files, w.comments = "", []string{"docs/a.md"}, nil }, false, "is documents only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			tc.world(&w)
			w.awaiting = true
			want := fmt.Sprintf("awaiting=%t\n", tc.want)
			for forge, run := range map[string]func(*testing.T, gateWorld) (int, string){"github": runGitHub, "gitea": runGitea} {
				code, out := run(t, w)
				if code != 0 || !strings.HasSuffix(out, want) || !strings.Contains(out, tc.line) {
					t.Errorf("%s: exit %d, want 0 ending %q and naming %q:\n%s", forge, code, want, tc.line, out)
				}
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge check runs on pull-request state events
func TestGateAwaitingFailsClosed(t *testing.T) {
	// #359: an unreadable head result leaves no awaiting= answer, so the
	// workflow runs Merge check in full rather than skipping it.
	w := healthyWorld()
	w.body, w.awaiting = "", true
	gh := w
	gh.ghNull = []string{"api --paginate repos/{owner}/{repo}/commits/" + shaA + "/check-runs?check_name=Merge%20check&per_page=100"}
	gt := w
	gt.giteaStatus = map[string]int{"/commits/" + shaA + "/statuses": http.StatusBadGateway}
	// null with an empty list's total must not read as "no result at the head".
	gtNull := w
	gtNull.giteaNull = []string{"/commits/" + shaA + "/statuses"}
	for forge, tc := range map[string]struct {
		w   gateWorld
		run func(*testing.T, gateWorld) (int, string)
	}{"github": {gh, runGitHub}, "gitea": {gt, runGitea}, "gitea null": {gtNull, runGitea}} {
		code, out := tc.run(t, tc.w)
		if code == 0 || strings.Contains(out, "awaiting=") || !strings.Contains(out, shaA) {
			t.Errorf("%s: exit %d, want non-zero, no awaiting= line, naming the head read:\n%s", forge, code, out)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge gate and CI workflow enforcement
// spec: openspec/specs/model-review/spec.md#Requirement: Portable enforcement and honest trust boundaries
// spec: harness / Merge gate judges only the default branch
// spec: model-review / Review record run and the Claude review-pr adapter
func TestGateGitea(t *testing.T) {
	// #143: one scenario, the same verdict and lines on GitHub and Gitea, except
	// where an owner ruling makes Gitea stricter. A nil github want is Gitea only.
	contentCommit := worldCommit{sha: shaContent, message: "fix: adjust script", parents: []string{shaA}, files: []string{"scripts/x.sh"}}
	mergeMain := worldCommit{sha: shaMerge, message: "Merge branch 'main' into claude/x", parents: []string{shaA, shaMainTip}, files: []string{"internal/other/main_only.go"}}
	giteaRerun := "review record at " + shaA + " is older than commit "
	manyDocs := make([]string, 120)
	for i := range manyDocs {
		manyDocs[i] = fmt.Sprintf("docs/%03d.md", i)
	}
	for _, tc := range []struct {
		name   string
		world  func(w *gateWorld)
		both   *forgeWant
		github *forgeWant
		gitea  *forgeWant
	}{
		{name: "documents only", world: func(w *gateWorld) {
			w.body, w.files, w.comments = "", []string{"docs/a.md", "openspec/config.yaml"}, nil
		},
			both: &forgeWant{0, []string{"is documents only (2 changed files)", "no open class:flake issue", "merge-check: ok"}}},
		{name: "documents only across pages", world: func(w *gateWorld) { w.body, w.files, w.comments = "", manyDocs, nil },
			both: &forgeWant{0, []string{"is documents only (120 changed files)"}}},
		{name: "markdown under .claude/agents is code", world: func(w *gateWorld) { w.files, w.comments = []string{".claude/agents/dev.md"}, nil },
			both: &forgeWant{1, []string{"code file: .claude/agents/dev.md", "no review record comment names reviewed-by: codex"}}},
		{name: "the review-pr skill is code", world: func(w *gateWorld) { w.files, w.comments = []string{".agents/skills/review-pr/SKILL.md"}, nil },
			both: &forgeWant{1, []string{"code file: .agents/skills/review-pr/SKILL.md", "no review record comment names reviewed-by: codex"}}},
		{name: "AGENTS.md is code (#606)", world: func(w *gateWorld) { w.files, w.comments = []string{"AGENTS.md"}, nil },
			both: &forgeWant{1, []string{"code file: AGENTS.md", "no review record comment names reviewed-by: codex"}}},
		{name: "a skill other than review-pr is code (#606)", world: func(w *gateWorld) { w.files, w.comments = []string{".agents/skills/handoff/SKILL.md"}, nil },
			both: &forgeWant{1, []string{"code file: .agents/skills/handoff/SKILL.md", "no review record comment names reviewed-by: codex"}}},
		{name: "record then an AGENTS.md commit (#606)", world: func(w *gateWorld) {
			w.commits = append(w.commits, worldCommit{sha: shaContent, message: "docs: reword the bar", parents: []string{shaA}, files: []string{"AGENTS.md"}})
		},
			github: &forgeWant{1, []string{"review record at " + shaA + " is older than content commit " + shaContent + "; request re-review"}},
			gitea:  &forgeWant{1, []string{giteaRerun + shaContent}}},
		{name: "record at head", world: func(*gateWorld) {},
			both: &forgeWant{0, []string{"reviewing agent: codex (record at " + shaA + "); the reviewer and models are self-reported", "merge-check: ok"}}},
		{name: "record then content commit", world: func(w *gateWorld) { w.commits = append(w.commits, contentCommit) },
			github: &forgeWant{1, []string{"review record at " + shaA + " is older than content commit " + shaContent + "; request re-review"}},
			gitea:  &forgeWant{1, []string{giteaRerun + shaContent + ", and on Gitea every commit after the review record needs a new review"}}},
		{name: "record then content commit, Gitea list oldest first", world: func(w *gateWorld) { w.commits, w.giteaOldestFirst = append(w.commits, contentCommit), true },
			gitea: &forgeWant{1, []string{giteaRerun + shaContent}}},
		{name: "record then merge of main", world: func(w *gateWorld) { w.commits = append(w.commits, mergeMain) },
			github: &forgeWant{0, []string{"reviewing agent: codex (record at " + shaA + ")"}},
			gitea:  &forgeWant{1, []string{giteaRerun + shaMerge + ", and on Gitea"}}},
		{name: "merge of main touching a changed file", world: func(w *gateWorld) {
			touching := mergeMain
			touching.files = []string{"scripts/x.sh"}
			w.commits = append(w.commits, touching)
		}, github: &forgeWant{1, []string{"review record at " + shaA + " is older than content commit " + shaMerge}},
			gitea: &forgeWant{1, []string{giteaRerun + shaMerge}}},
		// #554 (PR #550): the merge brings main's spec edit, then the archive
		// commit edits the same spec, so it is a PR file at the head.
		{name: "merge of main touching a spec file the archive then changes", world: func(w *gateWorld) {
			const spec = "openspec/specs/harness/spec.md"
			merge := mergeMain
			merge.files = []string{"internal/other/main_only.go", spec}
			archive := worldCommit{sha: shaArchive, message: "openspec: archive x", parents: []string{shaMerge},
				files: []string{spec, "openspec/changes/archive/2026-12-01-x/proposal.md"}}
			w.files = append(w.files, spec, "openspec/changes/archive/2026-12-01-x/proposal.md")
			w.commits = append(w.commits, merge, archive)
		}, github: &forgeWant{0, []string{"reviewing agent: codex (record at " + shaA + ")"}},
			gitea: &forgeWant{1, []string{giteaRerun + shaMerge}}},
		{name: "merge of main touching a shared reviewer contract", world: func(w *gateWorld) {
			touching := mergeMain
			touching.files = []string{".agents/contracts/developer.md"}
			w.files = append(w.files, ".agents/contracts/developer.md")
			w.commits = append(w.commits, touching)
		}, github: &forgeWant{1, []string{"review record at " + shaA + " is older than content commit " + shaMerge}},
			gitea: &forgeWant{1, []string{giteaRerun + shaMerge}}},
		{name: "record naming two commits", world: func(w *gateWorld) {
			w.commits = append(w.commits, contentCommit)
			w.comments = []string{"reviewed-by: codex\nReviewed at " + shaA + " and reviewed at " + shaContent + "."}
		}, both: &forgeWant{1, []string{"no review record comment names reviewed-by: codex"}}},
		{name: "re-review at the new head", world: func(w *gateWorld) {
			w.commits = append(w.commits, contentCommit)
			w.comments = append(w.comments, "reviewed-by: codex\nRe-reviewed at "+shaContent[:7]+"\nVerdict: APPROVE")
		}, both: &forgeWant{0, []string{"reviewing agent: codex (record at " + shaContent + ")"}}},
		{name: "draft", world: func(w *gateWorld) { w.draft, w.body = true, "implemented-by: claude (opus)\n" },
			// #605: a pull request turned draft after the event still fails.
			both: &forgeWant{1, []string{"no line starts reviewed-by:", "FAIL: the review check has 1 finding(s)", "merge-check: FAILED"}}},
		{name: "bot author", world: func(w *gateWorld) { w.bot, w.body = true, "reviewed-by: codex (gpt-6)\n" },
			both: &forgeWant{0, []string{"reviewing agent: codex"}}},
		{name: "open flake closed by the pull request", world: func(w *gateWorld) {
			w.issues = []worldIssue{{number: 40, flake: true, closedBy: []int{gatePR}}, {number: 41}}
		}, both: &forgeWant{0, []string{"closing #40 exempts pull request #12 (" + issueURL(40) + ")", "::warning::pull request #12 is exempt from the known-flake check by closing #40;"}}},
		{name: "open flake closed by another pull request", world: func(w *gateWorld) {
			w.issues = []worldIssue{{number: 40, flake: true, closedBy: []int{7}, neutered: []int{gatePR}}}
		}, both: &forgeWant{1, []string{"FAIL: known flakes are open and not closed by this pull request:", "  #40 " + issueURL(40) + " flaky"}}},
		{name: "closing reference past the first timeline page", world: func(w *gateWorld) {
			w.issues = []worldIssue{{number: 40, flake: true, closedBy: []int{gatePR}, noise: 60}}
		}, both: &forgeWant{0, []string{"closing #40 exempts pull request #12"}}},
		{name: "a labelled pull request is not a flake", world: func(w *gateWorld) {
			w.issues = []worldIssue{{number: 50, flake: true, pr: true}}
		}, both: &forgeWant{0, []string{"no open class:flake issue", "merge-check: ok"}}},
		{name: "file total disagrees with the files read", world: func(w *gateWorld) { w.giteaTotalSkew = map[string]int{fmt.Sprintf("/pulls/%d/files", gatePR): 1} },
			gitea: &forgeWant{2, []string{"unavailable: the read of the files of pull request #12 is incomplete: it has 2 of 3 entries"}}},
		{name: "null issue list", world: func(w *gateWorld) {
			w.ghNull = []string{"issue list --label class:flake --state open --json number,url,title --limit 100"}
		}, github: &forgeWant{2, []string{"unavailable: the read of open class:flake issues returned something other than what was asked for"}}},
		{name: "null label list", world: func(w *gateWorld) { w.ghNull = []string{"label list --json name --limit 100"} },
			github: &forgeWant{2, []string{"unavailable: the read of labels returned something other than what was asked for"}}},
		// #604: a pass earned on another base would stand at the head after a
		// retarget, so the gate refuses a base other than the default branch
		// before it reads any rule.
		{name: "base is not the default branch", world: func(w *gateWorld) {
			// Any rule read would answer unavailable (exit 2), so exit 1 shows none happened.
			w.base = "release"
			w.ghNull = []string{"api repos/{owner}/{repo}/rules/branches/main"}
			w.giteaStatus = map[string]int{"/branches/main": http.StatusNotFound}
		},
			both: &forgeWant{1, []string{"pull request #12 targets release, not the default branch main; the merge check judges only the default branch"}}},
		// #603: the rules read are the default branch's, by its name.
		{name: "default branch not named main", world: func(w *gateWorld) { w.base, w.defaultBranch = "trunk", "trunk" },
			github: &forgeWant{0, []string{"merge-check: ok"}},
			gitea:  &forgeWant{0, []string{"merge-check: ok"}}},
		// #635: the rule lines name the branch whose rules were read.
		{name: "default branch not named main, check not required", world: func(w *gateWorld) {
			w.base, w.defaultBranch, w.required = "trunk", "trunk", false
		}, github: &forgeWant{1, []string{"merge-check: no rule in force on trunk requires Required; rules found:", "merge-check: FAILED"}},
			gitea: &forgeWant{1, []string{"merge-check: no rule in force on trunk requires " + giteaRequired + "; branch protection", "merge-check: FAILED"}}},
		{name: "default branch not named main, up-to-date setting off", world: func(w *gateWorld) {
			w.base, w.defaultBranch, w.strict = "trunk", "trunk", false
		}, github: &forgeWant{1, []string{"strict_required_status_checks_policy=true; a head behind trunk could merge", "merge-check: FAILED"}},
			gitea: &forgeWant{1, []string{"block_on_outdated_branch=false; a head behind trunk could merge", "merge-check: FAILED"}}},
		{name: "default branch not named main, branch protection unreadable", world: func(w *gateWorld) {
			w.base, w.defaultBranch = "trunk", "trunk"
			w.giteaStatus = map[string]int{"/branch_protections/trunk": http.StatusForbidden}
		}, gitea: &forgeWant{0, []string{"so a head behind trunk is not checked here", "merge-check: ok"}}},
		{name: "null rules", world: func(w *gateWorld) { w.ghNull = []string{"api repos/{owner}/{repo}/rules/branches/main"} },
			github: &forgeWant{2, []string{"unavailable: the read of the rules in force on main returned something other than what was asked for"}}},
		{name: "label missing", world: func(w *gateWorld) {
			w.labels = []string{"bug"}
			w.issues = []worldIssue{{number: 41}}
		}, both: &forgeWant{1, []string{"FAIL: the label class:flake is missing"}}},
		{name: "up-to-date setting off", world: func(w *gateWorld) { w.strict = false },
			github: &forgeWant{1, []string{"strict_required_status_checks_policy=false", "a head behind main could merge", "merge-check: FAILED"}},
			gitea:  &forgeWant{1, []string{"block_on_outdated_branch=false; a head behind main could merge", "merge-check: FAILED"}}},
		// #255: ATEAM_REQUIRED_CHECKS names every context the rules must require.
		{name: "every listed check required", world: func(w *gateWorld) {
			w.checks, w.ghContexts = []string{"Required", "Merge check"}, []string{"Required", "Merge check", "Gate files"}
			w.giteaChecks = []string{giteaRequired, giteaMergeCheck}
			w.giteaContexts = []string{giteaRequired, giteaMergeCheck}
		}, github: &forgeWant{0, []string{"context=Required strict", "context=Merge check strict", "merge-check: ok"}},
			gitea: &forgeWant{0, []string{"context=" + giteaRequired + ", " + giteaMergeCheck + " required=true", "merge-check: ok"}}},
		{name: "a listed check not required", world: func(w *gateWorld) {
			w.checks, w.ghContexts = []string{"Required", "Merge check"}, []string{"Required", "Gate files"}
			w.giteaChecks = []string{giteaRequired, giteaMergeCheck}
		}, github: &forgeWant{1, []string{"context=Required strict", "no rule in force on main requires Merge check;", "merge-check: FAILED"}},
			gitea: &forgeWant{1, []string{"no rule in force on main requires " + giteaMergeCheck + ";", "merge-check: FAILED"}}},
		{name: "the default ignores a second required check", world: func(w *gateWorld) {
			w.ghContexts = []string{"Gate files", "Required"}
			w.giteaContexts = []string{giteaMergeCheck, giteaRequired}
		}, both: &forgeWant{0, []string{"merge-check: ok"}}},
		{name: "check not required", world: func(w *gateWorld) { w.required = false },
			both: &forgeWant{1, []string{"no rule in force on main requires", "merge-check: FAILED"}}},
		{name: "context listed but status checks off", world: func(w *gateWorld) { w.giteaChecksOff = true },
			gitea: &forgeWant{1, []string{"enable_status_check=false", "merge-check: FAILED"}}},
		{name: "glob context is not the exact check", world: func(w *gateWorld) { w.giteaContexts = []string{"CI / *"} },
			gitea: &forgeWant{1, []string{"no rule in force on main requires " + giteaRequired, "merge-check: FAILED"}}},
		// The job token cannot read the rule (owner ruling on #143: no extra
		// secrets), so the reader-level fields decide and strict is unverified.
		{name: "branch protection unreadable", world: func(w *gateWorld) { w.giteaStatus = map[string]int{"/branch_protections/main": http.StatusForbidden} },
			gitea: &forgeWant{0, []string{"block_on_outdated_branch=unverified", "rule strict=unverified (branch protection needs a repo-admin token",
				"\n::warning::the up-to-date rule is unverified", "merge-check: ok"}}},
		// Live Gitea 28.2: a non-admin token reads protected=true with an empty
		// effective_branch_protection_name, so the rule cannot even be named.
		{name: "rule name hidden from a reader", world: func(w *gateWorld) { w.giteaRuleHidden = true },
			gitea: &forgeWant{0, []string{"name=(hidden from this token)", "rule strict=unverified", "\n::warning::the up-to-date rule is unverified", "merge-check: ok"}}},
		{name: "rule name hidden and the check not required", world: func(w *gateWorld) {
			w.giteaRuleHidden = true
			w.required = false
		},
			gitea: &forgeWant{1, []string{"no rule in force on main requires " + giteaRequired, "merge-check: FAILED"}}},
		{name: "branch protection not found to a reader", world: func(w *gateWorld) { w.giteaStatus = map[string]int{"/branch_protections/main": http.StatusNotFound} },
			gitea: &forgeWant{0, []string{"rule strict=unverified", "merge-check: ok"}}},
		{name: "branch protection unreadable and the check not required", world: func(w *gateWorld) {
			w.required = false
			w.giteaStatus = map[string]int{"/branch_protections/main": http.StatusForbidden}
		},
			gitea: &forgeWant{1, []string{"no rule in force on main requires " + giteaRequired, "merge-check: FAILED"}}},
		{name: "branch protection unreadable and status checks off", world: func(w *gateWorld) {
			w.giteaChecksOff = true
			w.giteaStatus = map[string]int{"/branch_protections/main": http.StatusForbidden}
		},
			gitea: &forgeWant{1, []string{"enable_status_check=false", "merge-check: FAILED"}}},
		{name: "branch protection unreadable and the branch unprotected", world: func(w *gateWorld) {
			w.giteaUnprotected = true
			w.giteaStatus = map[string]int{"/branch_protections/main": http.StatusForbidden}
		},
			gitea: &forgeWant{1, []string{"no branch protection in force on main requires", "merge-check: FAILED"}}},
		{name: "branch protection read fails", world: func(w *gateWorld) { w.giteaStatus = map[string]int{"/branch_protections/main": http.StatusBadGateway} },
			gitea: &forgeWant{2, []string{"unavailable: the read of branch protection main failed", "HTTP 502"}}},
		{name: "branch protection unauthorized", world: func(w *gateWorld) {
			w.giteaStatus = map[string]int{"/branch_protections/main": http.StatusUnauthorized}
		},
			gitea: &forgeWant{2, []string{"unavailable: the read of branch protection main failed", "HTTP 401"}}},
		{name: "comments unreadable", world: func(w *gateWorld) {
			w.giteaStatus = map[string]int{fmt.Sprintf("/issues/%d/comments", gatePR): http.StatusBadGateway}
		},
			gitea: &forgeWant{2, []string{"unavailable: the read of the comments of pull request #12 failed"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			tc.world(&w)
			for _, run := range []struct {
				forge string
				want  *forgeWant
				run   func(*testing.T, gateWorld) (int, string)
			}{{"github", cmp.Or(tc.github, tc.both), runGitHub}, {"gitea", cmp.Or(tc.gitea, tc.both), runGitea}} {
				if run.want == nil {
					continue
				}
				code, out := run.run(t, w)
				if code != run.want.code {
					t.Errorf("%s: exit %d, want %d\n%s", run.forge, code, run.want.code, out)
				}
				for _, l := range run.want.lines {
					if !strings.Contains(out, l) {
						t.Errorf("%s: output lacks %q\n%s", run.forge, l, out)
					}
				}
				// The run line names the forge's Actions; an unverified
				// up-to-date setting always comes with its annotation.
				actions := map[string]string{"github": "(outside GitHub Actions;", "gitea": "(outside Gitea Actions;"}[run.forge]
				if !strings.Contains(out, actions) {
					t.Errorf("%s: run line lacks %q\n%s", run.forge, actions, out)
				}
				if strings.Contains(out, "strict=unverified") != strings.Contains(out, "\n::warning::the up-to-date rule is unverified") {
					t.Errorf("%s: strict=unverified and its ::warning:: line must appear together\n%s", run.forge, out)
				}
			}
		})
	}
}

// spec: harness / Merge check on pull_request_target
func TestGateEvent(t *testing.T) {
	// #402: pull_request_target is a pull-request run on GitHub, judged by the
	// pull_request rule; Gitea refuses it, and an unknown event stays refused,
	// both as a usage stop (exit 1), never a pass.
	contentCommit := worldCommit{sha: shaContent, message: "fix: adjust script", parents: []string{shaA}, files: []string{"scripts/x.sh"}}
	giteaRefusal := &forgeWant{1, []string{"pull_request_target is not supported on Gitea", "(pull_request) contexts"}}
	for _, tc := range []struct {
		name          string
		event         string
		world         func(w *gateWorld)
		github, gitea *forgeWant
	}{
		{"target, record at head", "pull_request_target", func(*gateWorld) {},
			&forgeWant{0, []string{"pull-request run for #12 (GitHub Actions, pull_request_target event)", "reviewing agent: codex", "merge-check: ok"}}, giteaRefusal},
		{"target, content commit after the record", "pull_request_target", func(w *gateWorld) { w.commits = append(w.commits, contentCommit) },
			&forgeWant{1, []string{"(GitHub Actions, pull_request_target event)", "older than content commit " + shaContent}}, giteaRefusal},
		{"target, awaiting probe with no line", "pull_request_target", func(w *gateWorld) { w.body, w.comments, w.awaiting = "", nil, true },
			&forgeWant{0, []string{"awaiting its review", "awaiting=true\n"}}, giteaRefusal},
		{"pull_request, record at head", "pull_request", func(*gateWorld) {},
			&forgeWant{0, []string{"(GitHub Actions, pull_request event)", "merge-check: ok"}},
			&forgeWant{0, []string{"(Gitea Actions, pull_request event)", "merge-check: ok"}}},
		{"unknown event", "workflow_run", func(*gateWorld) {},
			&forgeWant{1, []string{"event workflow_run has no rule here"}}, &forgeWant{1, []string{"event workflow_run has no rule here"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			tc.world(&w)
			w.event = tc.event
			for forge, run := range map[string]struct {
				want *forgeWant
				run  func(*testing.T, gateWorld) (int, string)
			}{"github": {tc.github, runGitHub}, "gitea": {tc.gitea, runGitea}} {
				code, out := run.run(t, w)
				if code != run.want.code {
					t.Errorf("%s: exit %d, want %d\n%s", forge, code, run.want.code, out)
				}
				for _, l := range run.want.lines {
					if !strings.Contains(out, l) {
						t.Errorf("%s: output lacks %q\n%s", forge, l, out)
					}
				}
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge check requires an approving review verdict
func TestGateVerdict(t *testing.T) {
	// #201: the latest record (the last record designating one commit) must
	// carry exactly one unfenced Verdict: APPROVE line.
	contentCommit := worldCommit{sha: shaContent, message: "fix: adjust script", parents: []string{shaA}, files: []string{"scripts/x.sh"}}
	record := func(sha, rest string) string {
		return "reviewed-by: codex (gpt-6, high)\nReviewed at " + sha[:7] + "\n" + rest
	}
	const fix = "the line to write: post a new review record from codex with Verdict: APPROVE naming the current head commit"
	finding := func(what string) []string {
		return []string{"review finding: the latest review record (at " + shaA + ") " + what, fix, "merge-check: FAILED"}
	}
	passAt := func(sha string) []string {
		return []string{"reviewing agent: codex (record at " + sha + ")", "merge-check: ok"}
	}
	for _, tc := range []struct {
		name    string
		world   func(w *gateWorld)
		code    int
		want    []string
		without []string
	}{
		{name: "approving record", world: func(w *gateWorld) { w.comments = []string{record(shaA, "Verdict: APPROVE\nno findings")} },
			code: 0, want: passAt(shaA)},
		{name: "approval value in lower case with spaces", world: func(w *gateWorld) { w.comments = []string{record(shaA, "  Verdict:   approve  ")} },
			code: 0, want: passAt(shaA)},
		// #677: the label is case-sensitive, so a lowercase verdict: label is
		// not a verdict, whether a reviewer typed it or a tool printed it.
		{name: "lowercase label alone is no verdict", world: func(w *gateWorld) { w.comments = []string{record(shaA, "  verdict:   approve  ")} },
			code: 1, want: finding("has no Verdict: line")},
		{name: "approval beside unfenced mutate output", world: func(w *gateWorld) {
			w.comments = []string{record(shaA, "Verdict: APPROVE\nMutation:\n  verdict: detection (each of the 1 mutant run(s) failed TestX with an expected assertion, and the after-run passed)")}
		}, code: 0, want: passAt(shaA)},
		{name: "rejection beside unfenced mutate output", world: func(w *gateWorld) {
			w.comments = []string{record(shaA, "Verdict: REQUEST CHANGES\nverdict: survivor (the mutant passed)")}
		}, code: 1, want: finding("says Verdict: REQUEST CHANGES")},
		{name: "rejecting record", world: func(w *gateWorld) { w.comments = []string{record(shaA, "Verdict: REQUEST CHANGES\nF1 high")} },
			code: 1, want: finding("says Verdict: REQUEST CHANGES")},
		{name: "rejection then a later approval at the new head", world: func(w *gateWorld) {
			w.commits = append(w.commits, contentCommit)
			w.comments = []string{record(shaA, "Verdict: REQUEST CHANGES"), record(shaContent, "Verdict: APPROVE")}
		}, code: 0, want: passAt(shaContent)},
		{name: "approval then a later rejection", world: func(w *gateWorld) {
			w.comments = []string{record(shaA, "Verdict: APPROVE"), record(shaA, "Verdict: REQUEST CHANGES")}
		}, code: 1, want: finding("says Verdict: REQUEST CHANGES")},
		{name: "missing verdict", world: func(w *gateWorld) { w.comments = []string{record(shaA, "looks fine")} },
			code: 1, want: finding("has no Verdict: line")},
		{name: "two verdict lines", world: func(w *gateWorld) { w.comments = []string{record(shaA, "Verdict: APPROVE\nVerdict: APPROVE")} },
			code: 1, want: finding("has 2 Verdict: lines")},
		{name: "approval only inside a fence", world: func(w *gateWorld) {
			w.comments = []string{record(shaA, "```text\nVerdict: APPROVE\n```")}
		}, code: 1, want: finding("has no Verdict: line")},
		{name: "fenced verdict beside an approval", world: func(w *gateWorld) {
			w.comments = []string{record(shaA, "Verdict: APPROVE\n~~~\nVerdict: REQUEST CHANGES\n~~~")}
		}, code: 0, want: passAt(shaA)},
		{name: "fenced record does not supersede a rejection", world: func(w *gateWorld) {
			w.comments = []string{record(shaA, "Verdict: REQUEST CHANGES"), "```\n" + record(shaA, "Verdict: APPROVE") + "\n```"}
		}, code: 1, want: finding("says Verdict: REQUEST CHANGES")},
		{name: "record only inside a fence", world: func(w *gateWorld) { w.comments = []string{"```\n" + record(shaA, "Verdict: APPROVE") + "\n```"} },
			code: 1, want: []string{"no review record comment names reviewed-by: codex"}, without: []string{"latest review record"}},
		{name: "fenced reviewed-by of another agent", world: func(w *gateWorld) {
			w.comments = []string{record(shaA, "Verdict: APPROVE\n```\nreviewed-by: claude (opus)\n```")}
		}, code: 0, want: passAt(shaA)},
		{name: "fenced Reviewed at of an older commit", world: func(w *gateWorld) {
			w.commits = append(w.commits, contentCommit)
			w.comments = []string{record(shaContent, "Verdict: APPROVE\n```\nReviewed at "+shaA[:7]+"\n```")}
		}, code: 0, want: passAt(shaContent)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			tc.world(&w)
			for forge, run := range map[string]func(*testing.T, gateWorld) (int, string){"github": runGitHub, "gitea": runGitea} {
				code, out := run(t, w)
				if code != tc.code {
					t.Errorf("%s: exit %d, want %d\n%s", forge, code, tc.code, out)
				}
				for _, l := range tc.want {
					if !strings.Contains(out, l) {
						t.Errorf("%s: output lacks %q\n%s", forge, l, out)
					}
				}
				for _, l := range tc.without {
					if strings.Contains(out, l) {
						t.Errorf("%s: output has %q\n%s", forge, l, out)
					}
				}
			}
		})
	}
}

// spec: model-review / Quoted dissent and malformed later records
// spec: openspec/specs/harness/spec.md#Requirement: Merge check requires an approving review verdict
func TestGateQuotedRecord(t *testing.T) {
	// #457: a later record quoting dissent keeps its own verdict, and a later
	// comment naming the reviewer and a verdict never drops out silently.
	contentCommit := worldCommit{sha: shaContent, message: "fix: adjust script", parents: []string{shaA}, files: []string{"scripts/x.sh"}}
	record := func(sha, rest string) string {
		return "reviewed-by: codex (gpt-6, high)\nReviewed at " + sha[:7] + "\n" + rest
	}
	rejected := "review finding: the latest review record (at " + shaContent + ") says Verdict: REQUEST CHANGES"
	malformed := func(n, of int, why string) string {
		return fmt.Sprintf("review finding: comment %d of %d, after the review record at %s, names reviewed-by: codex and a Verdict: line but is not a review record: %s", n, of, shaContent, why)
	}
	const notRecord = "is not a review record"
	const twoCommits = "it designates more than one commit, or one that is not exactly one commit of this pull request"
	approve := record(shaContent, "Verdict: APPROVE")
	for _, tc := range []struct {
		name     string
		comments []string
		code     int
		want     []string
		without  []string
	}{
		{name: "quoted dissent keeps the rejection",
			comments: []string{approve, record(shaContent, "Verdict: REQUEST CHANGES\nDissent:\n> reviewed-by: gemini (gemini-3-pro, high)\n> Verdict: APPROVE")},
			code:     1, want: []string{rejected}, without: []string{notRecord}},
		{name: "quoted older head",
			comments: []string{approve, record(shaContent, "Verdict: REQUEST CHANGES\n> Head: "+shaA[:7])},
			code:     1, want: []string{rejected}, without: []string{notRecord}},
		{name: "quoting approval passes",
			comments: []string{record(shaA, "Verdict: REQUEST CHANGES"), record(shaContent, "Verdict: APPROVE\n> reviewed-by: gemini (gemini-3-pro, high)\n> Head: "+shaA[:7]+"\n> Verdict: REQUEST CHANGES")},
			code:     0, want: []string{"reviewing agent: codex (record at " + shaContent + ")", "merge-check: ok"}},
		{name: "second agent unquoted",
			comments: []string{approve, record(shaContent, "reviewed-by: gemini (gemini-3-pro, high)\nVerdict: REQUEST CHANGES")},
			code:     1, want: []string{malformed(2, 2, "outside quotations and code fences it names more than one reviewing agent, or none")}},
		{name: "two designated commits",
			comments: []string{approve, record(shaContent, "Head: "+shaA[:7]+"\nVerdict: REQUEST CHANGES")},
			code:     1, want: []string{malformed(2, 2, twoCommits)}},
		{name: "commit outside the pull request",
			comments: []string{approve, record(shaMainTip, "Verdict: REQUEST CHANGES"), "thanks"},
			code:     1, want: []string{malformed(2, 3, twoCommits)}},
		{name: "no designated commit",
			comments: []string{approve, "reviewed-by: codex (gpt-6, high)\nVerdict: REQUEST CHANGES"},
			code:     1, want: []string{malformed(2, 2, "it designates no reviewed commit outside quotations and code fences")}},
		{name: "quoted own reviewer line",
			comments: []string{approve, "> reviewed-by: codex (gpt-6, high)\nReviewed at " + shaContent[:7] + "\nVerdict: REQUEST CHANGES"},
			code:     1, want: []string{malformed(2, 2, "outside quotations and code fences it names more than one reviewing agent, or none")}},
		{name: "quoted verdict in a malformed comment",
			comments: []string{approve, record(shaContent, "Head: "+shaA[:7]+"\n> > Verdict: REQUEST CHANGES")},
			code:     1, want: []string{malformed(2, 2, twoCommits)}},
		{name: "another agent's record quoting the reviewer",
			comments: []string{approve, "reviewed-by: gemini (gemini-3-pro, high)\nReviewed at " + shaContent[:7] + "\nVerdict: REQUEST CHANGES\n> reviewed-by: codex (gpt-6, high)"},
			code:     1, want: []string{malformed(2, 2, "outside quotations and code fences it is a record by gemini")}},
		{name: "anonymous heading with two commits",
			comments: []string{approve, "### Independent Cross-Agent Review\nReviewed at " + shaContent[:7] + "\nHead: " + shaA[:7] + "\nVerdict: REQUEST CHANGES"},
			code:     1, want: []string{malformed(2, 2, twoCommits)}},
		{name: "later comment with only a lowercase verdict label", // #677
			comments: []string{approve, record(shaContent, "Head: "+shaA[:7]+"\nverdict: detection (the mutant failed)")},
			code:     0, want: []string{"merge-check: ok"}, without: []string{notRecord}},
		{name: "later handoff without a verdict",
			comments: []string{approve, "Constraints: implemented-by: claude (opus, high); reviewed-by: codex (gpt-6, high). Head: " + shaA[:7]},
			code:     0, want: []string{"merge-check: ok"}, without: []string{notRecord}},
		{name: "later fenced record",
			comments: []string{approve, "```\n" + record(shaA, "Head: "+shaContent[:7]+"\nVerdict: REQUEST CHANGES") + "\n```"},
			code:     0, want: []string{"merge-check: ok"}, without: []string{notRecord}},
		{name: "malformed comment before the record",
			comments: []string{record(shaContent, "Head: "+shaA[:7]+"\nVerdict: REQUEST CHANGES"), approve},
			code:     0, want: []string{"merge-check: ok"}, without: []string{notRecord}},
		{name: "later record by another agent",
			comments: []string{approve, "reviewed-by: gemini (gemini-3-pro, high)\nReviewed at " + shaContent[:7] + "\nVerdict: REQUEST CHANGES"},
			code:     0, want: []string{"merge-check: ok"}, without: []string{notRecord}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			w.commits = append(w.commits, contentCommit)
			w.comments = tc.comments
			for forge, run := range map[string]func(*testing.T, gateWorld) (int, string){"github": runGitHub, "gitea": runGitea} {
				code, out := run(t, w)
				if code != tc.code {
					t.Errorf("%s: exit %d, want %d\n%s", forge, code, tc.code, out)
				}
				for _, l := range tc.want {
					if !strings.Contains(out, l) {
						t.Errorf("%s: output lacks %q\n%s", forge, l, out)
					}
				}
				for _, l := range tc.without {
					if strings.Contains(out, l) {
						t.Errorf("%s: output has %q\n%s", forge, l, out)
					}
				}
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge check notes an unapproved OpenSpec change
// spec: harness / Judge approvals under the hold-my-beer opt-in
func TestGateApprovalNote(t *testing.T) {
	const (
		fooTasks  = "openspec/changes/foo/tasks.md"
		fooProp   = "openspec/changes/foo/proposal.md"
		note      = "merge-check: note: OpenSpec change foo has no Approved-by; the spec was not human-reviewed"
		anyNote   = "merge-check: note: OpenSpec change"
		archived  = "openspec/changes/archive/2026-10-26-bar/proposal.md"
		unchecked = "merge-check: note: " + fooProp + " was not read, so its Approved-by is unchecked"
	)
	for _, tc := range []struct {
		name    string
		world   func(w *gateWorld)
		forges  []string
		want    []string
		without []string
	}{
		{name: "unapproved change on a code pull request", world: func(w *gateWorld) {
			w.files = []string{fooTasks, fooProp, "scripts/x.sh"}
			w.proposals = map[string]string{fooProp: "# p\n\nApproved-by:\n"}
		}, want: []string{note, "merge-check: ok"}},
		{name: "approved change", world: func(w *gateWorld) {
			w.files = []string{fooTasks, "scripts/x.sh"}
			w.proposals = map[string]string{fooProp: "# p\n\nApproved-by: Owner (2026-10-26)\n"}
		}, want: []string{"merge-check: ok"}, without: []string{anyNote, "merge-check: note:"}},
		{name: "judged change", world: func(w *gateWorld) {
			w.files = []string{fooTasks, fooProp, "scripts/x.sh"}
			w.proposals = map[string]string{fooProp: "# p\n\nApproved-by:\nJudged-by: codex (gpt-6-astra, high) sha256:dc711ee07ab1\n"}
		}, want: []string{"merge-check: note: OpenSpec change foo was judged by codex (gpt-6-astra, high), not owner-reviewed\n", "merge-check: ok"}, without: []string{note}},
		{name: "owner approval beside a judged line", world: func(w *gateWorld) {
			w.files = []string{fooTasks, "scripts/x.sh"}
			w.proposals = map[string]string{fooProp: "# p\n\nApproved-by: Owner (2026-11-26)\nJudged-by: codex (gpt-6-astra, high)\n"}
		}, want: []string{"merge-check: ok"}, without: []string{anyNote}},
		{name: "judged line only inside a fence", world: func(w *gateWorld) {
			w.files = []string{fooTasks, "scripts/x.sh"}
			w.proposals = map[string]string{fooProp: "Approved-by:\n```\nJudged-by: codex (gpt-6-astra, high)\n```\n"}
		}, want: []string{note}, without: []string{"was judged by"}},
		{name: "header only inside a fence", world: func(w *gateWorld) {
			w.files = []string{fooTasks, "scripts/x.sh"}
			w.proposals = map[string]string{fooProp: "```\nApproved-by: Owner (2026-10-26)\n```\n"}
		}, want: []string{note}},
		{name: "archived change with no proposal", world: func(w *gateWorld) {
			w.files = []string{"openspec/changes/archive/2026-10-26-bar/tasks.md", "scripts/x.sh"}
			w.proposalsMissing = []string{archived}
		}, want: []string{"merge-check: note: OpenSpec change 2026-10-26-bar has no Approved-by", "merge-check: ok"}},
		{name: "two changes, each noted once", world: func(w *gateWorld) {
			w.files = []string{fooTasks, fooProp, "openspec/changes/zed/tasks.md", "scripts/x.sh"}
			w.proposals = map[string]string{fooProp: "Approved-by:\n", "openspec/changes/zed/proposal.md": "Approved-by:\n"}
		}, want: []string{note, "OpenSpec change zed has no Approved-by"}},
		{name: "files outside a change directory", world: func(w *gateWorld) {
			w.files = []string{"openspec/changes/README.md", "openspec/changes/archive/notes.md", "openspec/specs/harness/spec.md", "scripts/x.sh"}
		}, want: []string{"merge-check: ok"}, without: []string{"merge-check: note:"}},
		{name: "documents-only pull request", world: func(w *gateWorld) {
			w.body, w.files, w.comments = "", []string{fooProp}, nil
			w.proposals = map[string]string{fooProp: "Approved-by:\n"}
		}, want: []string{"is documents only"}, without: []string{anyNote}},
		{name: "read failure on GitHub", forges: []string{"github"}, world: func(w *gateWorld) {
			w.files = []string{fooTasks, "scripts/x.sh"}
		}, want: []string{unchecked, "merge-check: ok"}, without: []string{anyNote}},
		{name: "read failure on Gitea", forges: []string{"gitea"}, world: func(w *gateWorld) {
			w.files = []string{fooTasks, "scripts/x.sh"}
			w.giteaStatus = map[string]int{"/contents/" + fooProp: http.StatusBadGateway}
		}, want: []string{unchecked, "HTTP 502", "merge-check: ok"}, without: []string{anyNote}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			tc.world(&w)
			runs := map[string]func(*testing.T, gateWorld) (int, string){"github": runGitHub, "gitea": runGitea}
			forges := tc.forges
			if forges == nil {
				forges = []string{"github", "gitea"}
			}
			for _, forge := range forges {
				code, out := runs[forge](t, w)
				if code != 0 {
					t.Errorf("%s: exit %d, want 0: a note never changes the verdict\n%s", forge, code, out)
				}
				for _, l := range tc.want {
					if !strings.Contains(out, l) {
						t.Errorf("%s: output lacks %q\n%s", forge, l, out)
					}
				}
				for _, l := range tc.without {
					if strings.Contains(out, l) {
						t.Errorf("%s: output has %q\n%s", forge, l, out)
					}
				}
				if strings.Count(out, note) > 1 {
					t.Errorf("%s: the note for foo appears more than once\n%s", forge, out)
				}
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge gate and CI workflow enforcement
// spec: openspec/specs/harness/spec.md#Requirement: Merge check requires an approving review verdict
func TestGateRecordBoundaries(t *testing.T) {
	// The boundary checks that replace jq's lookaheads and Unicode \b in
	// scripts/merge-check.sh. Expectations were generated by that script's jq
	// is_record and designated_commit_indices (reviewer codex, commits A then
	// C); the test itself needs no jq.
	commits := []gateCommit{{SHA: shaA}, {SHA: shaContent}}
	for _, tc := range []struct {
		body   string
		record bool
		idxs   []int
	}{
		{"Reviewed at 99d19a4.", false, []int{0}},
		{"Reviewed at 99d19a4x", false, nil},
		{"Reviewed at 99d19a4g", false, nil},
		{"Reviewed at 99d19a4G", false, nil},
		{"Reviewed at `99d19a4`", false, []int{0}},
		{"prereviewed at 99d19a4", false, nil},
		{"éreviewed at 99d19a4", false, nil},
		{"_reviewed at 99d19a4", false, nil},
		{"Ⅰreviewed at 99d19a4", false, nil},
		{"²reviewed at 99d19a4", false, nil},
		{"-reviewed at 99d19a4", false, []int{0}},
		{"xre-reviewed at 99d19a4", false, []int{0}},
		{"Reviewed head commit 7413d0cg", false, nil},
		{"Reviewed head commit 7413d0c-", false, []int{1}},
		{"xreviewed head commit 7413d0c", false, nil},
		{"Reviewed base 99d19a4 → head 7413d0c", false, []int{1}},
		{"aReviewed base 99d19a4 → head 7413d0c", false, nil},
		{"Reviewed base 99d19a4 → head 7413d0cz", false, nil},
		{"Head: 7413d0c", false, []int{1}},
		{"Head: 7413d0cq", false, nil},
		{"x\nreviewed-commit: 99d19a4", false, []int{0}},
		{"x reviewed-commit: 99d19a4", false, nil},
		{"reviewed-by: codex", true, nil},
		{"reviewed-by: codexy", false, nil},
		{"reviewed-by: codex2", false, nil},
		{"reviewed-by: codex.", true, nil},
		{"reviewed-by: codexé", false, nil},
		{"reviewed-by:`codex`", true, nil},
		{"Reviewed-By: Codex", true, nil},
		{"### Independent Cross-Agent Review", true, nil},
		{"### Independent Cross-Agent Reviewer", false, nil},
		{"### Independent Cross-Agent Review_x", false, nil},
		{"### Independent Cross-Agent Review2", false, nil},
		{"### Independent Cross-Agent Reviewé", false, nil},
		{"### Independent Cross-Agent Review (codex)", true, nil},
		{"### Independent Cross-Agent Review (claude)", false, nil},
		{"  ### Independent Cross-Agent Review: codex", true, nil},
		{"### Independent Cross-Agent Review\nreviewed-by: claude", false, nil},
		{"reviewed-by: codex\n### Independent Cross-Agent Review (claude)", true, nil},
		// #201: lines inside ``` and ~~~ fences are not read.
		{"```\nreviewed-by: codex\n```", false, nil},
		{"~~~\n### Independent Cross-Agent Review\n~~~", false, nil},
		{"reviewed-by: codex\n```\nreviewed-by: claude\n```", true, nil},
		{"```\nReviewed at 99d19a4\n```", false, nil},
		{"Reviewed at 7413d0c\n~~~\nReviewed at 99d19a4\n~~~", false, []int{1}},
		{"reviewed-commit: 99d19a4\n```\nHead: 7413d0c\n```", false, []int{0}},
	} {
		if got := gateIsRecord(tc.body, "codex"); got != tc.record {
			t.Errorf("gateIsRecord(%q) = %t, want %t", tc.body, got, tc.record)
		}
		if got := gateDesignated(tc.body, commits); !slices.Equal(got, tc.idxs) {
			t.Errorf("gateDesignated(%q) = %v, want %v", tc.body, got, tc.idxs)
		}
	}
}

// spec: harness / Gate reads retry transient forge failures
func TestGateReadRetry(t *testing.T) {
	// #441: a read that fails briefly must not decide the run, a read that
	// keeps failing must still be unavailable after four attempts, and a 4xx
	// answer the gate reads as an answer must be read once.
	ghFiles := fmt.Sprintf("api --paginate repos/{owner}/{repo}/pulls/%d/files?per_page=100", gatePR)
	gtFiles := fmt.Sprintf("/pulls/%d/files", gatePR)
	const archived = "openspec/changes/archive/2026-10-26-bar/proposal.md"
	ghArchived := "api repos/{owner}/{repo}/contents/" + archived + "?ref=" + shaA
	gtArchived := "/contents/" + archived
	_, ghHealthy := runGitHub(t, healthyWorld())
	_, gtHealthy := runGitea(t, healthyWorld())
	for _, tc := range []struct {
		name  string
		run   func(*testing.T, gateWorld) (int, string)
		world func(*gateWorld)
		read  string
		calls int
		code  int
		same  string // when set, the output must equal this healthy run's
		want  string
	}{
		{name: "github files read fails twice then answers", run: runGitHub, world: func(w *gateWorld) { w.ghFail = map[string]int{ghFiles: 2} }, read: ghFiles, calls: 3, same: ghHealthy},
		{name: "github files read fails every attempt", run: runGitHub, world: func(w *gateWorld) { w.ghFail = map[string]int{ghFiles: 99} }, read: ghFiles, calls: 4, code: 2, want: "merge-check: unavailable: the read of"},
		{name: "github 404 proposal read once", run: runGitHub, world: func(w *gateWorld) {
			w.files = []string{"openspec/changes/archive/2026-10-26-bar/tasks.md", "scripts/x.sh"}
			w.proposalsMissing = []string{archived}
		}, read: ghArchived, calls: 1, want: "OpenSpec change 2026-10-26-bar has no Approved-by"},
		{name: "gitea files read fails twice then answers", run: runGitea, world: func(w *gateWorld) { w.giteaFail = map[string]int{gtFiles: 2} }, read: gtFiles, calls: 3, same: gtHealthy},
		{name: "gitea files read fails every attempt", run: runGitea, world: func(w *gateWorld) { w.giteaFail = map[string]int{gtFiles: 99} }, read: gtFiles, calls: 4, code: 2, want: "merge-check: unavailable: the read of"},
		{name: "gitea 404 proposal read once", run: runGitea, world: func(w *gateWorld) {
			w.files = []string{"openspec/changes/archive/2026-10-26-bar/tasks.md", "scripts/x.sh"}
		}, read: gtArchived, calls: 1, want: "OpenSpec change 2026-10-26-bar has no Approved-by"},
		{name: "gitea 403 branch protection read once", run: runGitea, world: func(w *gateWorld) {
			w.giteaStatus = map[string]int{"/branch_protections/main": http.StatusForbidden}
		}, read: "/branch_protections/main", calls: 1, want: "merge-check: ok"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			tc.world(&w)
			w.calls = map[string]int{}
			code, out := tc.run(t, w)
			if code != tc.code || (tc.same != "" && out != tc.same) || !strings.Contains(out, tc.want) {
				t.Errorf("exit %d, want %d with %q (healthy run %q):\n%s", code, tc.code, tc.want, tc.same, out)
			}
			if got := w.calls[tc.read]; got != tc.calls {
				t.Errorf("read %s %d times, want %d", tc.read, got, tc.calls)
			}
		})
	}
}

// spec: harness / Gate reads retry transient forge failures
func TestGiteaTransient(t *testing.T) {
	// Which Gitea read errors are worth another attempt (#441, design D1 B).
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"500", fmt.Errorf("read: %w", &forgeStatusError{code: 500}), true},
		{"503", &forgeStatusError{code: 503}, true},
		{"403 is an answer", &forgeStatusError{code: 403}, false},
		{"404 is an answer", &forgeStatusError{code: 404}, false},
		{"429 is an answer", &forgeStatusError{code: 429}, false},
		{"no response", fmt.Errorf("read review evidence: %w", &url.Error{Op: "Get", URL: "https://x", Err: errors.New("connection reset")}), true},
		{"body does not decode", errors.New("decode review evidence: unexpected end of JSON input"), false},
	} {
		if got := giteaTransient(tc.err); got != tc.want {
			t.Errorf("%s: giteaTransient = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// spec: harness / Gate reads retry transient forge failures
func TestGateRetryStopsOnContext(t *testing.T) {
	// A cancelled run stops waiting at once and reports the last failure.
	saved := gateRetryWaits
	gateRetryWaits = []time.Duration{time.Hour}
	t.Cleanup(func() { gateRetryWaits = saved })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	err := gateRetry(ctx, func() error { calls++; return errors.New("HTTP 500") }, func(error) bool { return true })
	if err == nil || calls != 1 {
		t.Fatalf("gateRetry = %v after %d calls, want the error after 1", err, calls)
	}
}

// spec: model-review / Review record run and the Claude review-pr adapter
func TestGateRecordRun(t *testing.T) {
	// The policy ranks codex:gpt-6-astra at frontier with high in the high band;
	// the expected lines are the #467 reproduction and the D1-D3 wording.
	const policy = `{"version":1,
"model_tiers":{"frontier":["claude:opus","codex:gpt-6-astra"],"workhorse":["codex:gpt-5.4"],"light":[]},
"effort_bands":{"claude":{"low":["low"],"mid":["medium"],"high":["high","xhigh"]},"codex":{"low":["low"],"mid":["medium"],"high":["high","xhigh"]},"gemini":{"low":["low"],"mid":["medium"],"high":["high"]}}}`
	const body = "implemented-by: claude (opus, high)\nreviewed-by: codex (gpt-6-astra, high)\n"
	record := func(line string) string { return line + "\nReviewed at " + shaA[:7] + "\nVerdict: APPROVE" }
	const differs = "the latest review record (at " + shaA + ") names reviewed-by: "
	const noRun = "the latest review record (at " + shaA + ") names no reviewed-by: run, and the description's reviewed-by: line names codex (gpt-6-astra, high)"
	for _, tc := range []struct {
		name  string
		world func(w *gateWorld)
		want  forgeWant
	}{
		{"record names the line's run, case and spaces folded", func(w *gateWorld) { w.comments = []string{record("reviewed-by: codex (GPT-6 Astra, High)")} },
			forgeWant{0, []string{"strength: pass", "merge-check: ok"}}},
		{"record by a weaker run than the line claims (#467)", func(w *gateWorld) { w.comments = []string{record("reviewed-by: codex (gpt-5.4, low)")} },
			forgeWant{1, []string{differs + "codex (gpt-5.4, low), and the description's reviewed-by: line names codex (gpt-6-astra, high)"}}},
		{"same model, another effort in the same band", func(w *gateWorld) { w.comments = []string{record("reviewed-by: codex (gpt-6-astra, xhigh)")} },
			forgeWant{1, []string{differs + "codex (gpt-6-astra, xhigh)"}}},
		{"record names no run", func(w *gateWorld) { w.comments = []string{record("reviewed-by: codex")} },
			forgeWant{1, []string{noRun}}},
		{"heading-only record", func(w *gateWorld) { w.comments = []string{record("### Independent Cross-Agent Review")} },
			forgeWant{1, []string{noRun}}},
		{"a later mismatching record is not passed over for an older match", func(w *gateWorld) {
			w.comments = []string{record("reviewed-by: codex (gpt-6-astra, high)"), record("reviewed-by: codex (gpt-5.4, low)")}
		}, forgeWant{1, []string{differs + "codex (gpt-5.4, low)"}}},
		{"a quoted run is not the record's (#457)", func(w *gateWorld) {
			w.comments = []string{record("> reviewed-by: codex (gpt-6-astra, high)\nreviewed-by: codex (gpt-5.4, low)")}
		}, forgeWant{1, []string{differs + "codex (gpt-5.4, low)"}}},
		{"a bot's pull request is compared too", func(w *gateWorld) {
			w.bot, w.body, w.comments = true, "reviewed-by: codex (gpt-6-astra, high)\n", []string{record("reviewed-by: codex (gpt-5.4, low)")}
		}, forgeWant{1, []string{differs + "codex (gpt-5.4, low)"}}},
		{"a bot's line whose group reads as no run (review round 1)", func(w *gateWorld) {
			w.bot, w.body, w.comments = true, "reviewed-by: codex ( , )\n", []string{record("reviewed-by: codex")}
		}, forgeWant{1, []string{"the reviewed-by: group must hold exactly one model, effort pair, which the review record is compared with"}}},
		{"a bot's line with two runs", func(w *gateWorld) {
			w.bot, w.body, w.comments = true, "reviewed-by: codex (gpt-6-astra, high, gpt-5.4, low)\n", []string{record("reviewed-by: codex (gpt-6-astra, high)")}
		}, forgeWant{1, []string{"the reviewed-by: group must hold exactly one model, effort pair"}}},
		{"a bot's line whose run cannot be read", func(w *gateWorld) {
			w.bot, w.body, w.comments = true, "reviewed-by: codex (gpt:6, high)\n", []string{record("reviewed-by: codex (gpt-6-astra, high)")}
		}, forgeWant{1, []string{"the description's reviewed-by: run cannot be compared with the review record (at " + shaA + ")"}}},
		{"without a policy the line's run is not compared", func(w *gateWorld) {
			w.policy, w.comments = "", []string{record("reviewed-by: codex (gpt-5.4, low)")}
		}, forgeWant{0, []string{"merge-check: ok"}}},
		{"the Claude review-pr adapter is code", func(w *gateWorld) {
			w.policy, w.files, w.comments = "", []string{".claude/skills/review-pr/SKILL.md"}, nil
		},
			forgeWant{1, []string{"code file: .claude/skills/review-pr/SKILL.md", "no review record comment names reviewed-by: codex"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			w.body, w.policy = body, policy
			tc.world(&w)
			for forge, run := range map[string]func(*testing.T, gateWorld) (int, string){"github": runGitHub, "gitea": runGitea} {
				code, out := run(t, w)
				if code != tc.want.code {
					t.Errorf("%s: exit %d, want %d\n%s", forge, code, tc.want.code, out)
				}
				for _, l := range tc.want.lines {
					if !strings.Contains(out, l) {
						t.Errorf("%s: output lacks %q\n%s", forge, l, out)
					}
				}
			}
		})
	}
}

// FuzzGateGroups pins the pairing the #455 fix relies on: every agent a group
// counts or reports is one gateAgents names on the line, every run's agent is a
// group's agent, and an agent the line names either has a run or is reported
// as ungrouped, never neither (an empty group is no run: review round 1).
//
// spec: model-review / Every implementing run on the implemented-by line
func FuzzGateGroups(f *testing.F) {
	for _, seed := range []string{
		" claude (sonnet, low), codex (gpt-6-astra, high)",
		" claude (opus, high) with codex",
		" claude (opus, high), xcodex (notes)",
		" `Claude`(opus), `gemini` (pro, high) and Codex(gpt-6, xhigh)",
		" claude (a, gemini (b, high)",
		" claude () (implementation), codex-claude (x)",
		" (author) claude",
		" claude (sonnet, low), codex ()",
		" claude (sonnet, low), codex ( , )",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, line string) {
		named := gateAgents(line)
		grouped := gateGroupAgents(line)
		for _, a := range grouped {
			if !slices.Contains(named, a) {
				t.Fatalf("%q: group agent %q is not an agent gateAgents names (%v)", line, a, named)
			}
		}
		for _, a := range gateUngrouped(line) {
			if !slices.Contains(named, a) {
				t.Fatalf("%q: ungrouped %q is not an agent gateAgents names (%v)", line, a, named)
			}
		}
		var ran []string
		for _, r := range gateRuns(line) {
			agent, _, _ := strings.Cut(r, ":")
			if !slices.Contains(grouped, agent) {
				t.Fatalf("%q: run %q has no group agent in %v", line, r, grouped)
			}
			ran = append(ran, agent)
		}
		// The group-to-run obligation (review round 1): a named agent the line
		// accepts has a run, so none drops out of the comparison.
		ungrouped := gateUngrouped(line)
		for _, a := range named {
			if !slices.Contains(ran, a) && !slices.Contains(ungrouped, a) {
				t.Fatalf("%q: agent %q has no run and is not reported (runs %v, ungrouped %v)", line, a, gateRuns(line), ungrouped)
			}
		}
	})
}

// TestGateEveryImplementingAgent runs reviewLines in process on the #455 lines:
// the second group is a run for the strength comparison and the different-agent
// rule, and an agent the line names counts only with a group of its own.
//
// spec: model-review / Every implementing run on the implemented-by line
func TestGateEveryImplementingAgent(t *testing.T) {
	tiers := func(cross bool) string {
		return fmt.Sprintf(`{"version":1,
"model_tiers":{"frontier":["claude:opus","codex:gpt-6-astra"],"workhorse":["claude:sonnet","gemini:gemini-4-argon"]},
"effort_bands":{"claude":{"low":["low"],"high":["high"]},"codex":{"high":["high"]},"gemini":{"high":["high"]}},
"cross_provider":%t}`, cross)
	}
	const two = "implemented-by: claude (sonnet, low), codex (gpt-6-astra, high)\n"
	for _, tc := range []struct {
		name, body, policy, says string
		findings                 int
	}{
		{"same agent as the first", two + "reviewed-by: claude (sonnet, low)\n", tiers(true), "the reviewed-by: line names claude, which the implemented-by: line names; another agent (gemini) reviews; the line to write: reviewed-by: gemini", 1},
		{"same agent as the second", two + "reviewed-by: codex (gpt-6-astra, high)\n", tiers(true), "the reviewed-by: line names codex, which the implemented-by: line names; another agent (gemini) reviews", 1},
		{"weaker than the second run", two + "reviewed-by: claude (sonnet, low)\n", tiers(false), "reviewer claude (sonnet, low) is workhorse tier, weaker than implementer codex (gpt-6-astra, high) at frontier tier", 1},
		{"agent without a group", "implemented-by: claude (opus, high) with codex\nreviewed-by: gemini (gemini-4-argon, high)\n", tiers(true), "the implemented-by: line names codex with no (<model>, <effort>) group of its own", 1},
		{"no agent left", "implemented-by: claude (opus, high), gemini (gemini-4-argon, high), codex (gpt-6-astra, high)\nreviewed-by: gemini (gemini-4-argon, high)\n", tiers(true), "no other agent is left to review", 1},
		// Review round 1: an empty later group is no run, so its agent is not accounted for.
		{"empty later group", "implemented-by: claude (sonnet, low), codex ()\nreviewed-by: claude (sonnet, low)\n", tiers(false), "the implemented-by: line names codex with no (<model>, <effort>) group of its own, or an empty one", 1},
		{"blank later group", "implemented-by: claude (sonnet, low), codex ( \t )\nreviewed-by: gemini (gemini-4-argon, high)\n", tiers(true), "the implemented-by: line names codex with no (<model>, <effort>) group of its own, or an empty one", 1},
		{"comma-only later group", "implemented-by: claude (sonnet, low), codex ( , )\nreviewed-by: claude (sonnet, low)\n", tiers(false), "the implemented-by: line names codex with no (<model>, <effort>) group of its own, or an empty one", 1},
		{"both runs compared and passed", two + "reviewed-by: claude (opus, high)\n", tiers(false), "strength: pass", 0},
		{"a name inside a word is no agent", "implemented-by: claude (opus, high), xcodex (notes)\nreviewed-by: codex (gpt-6-astra, high)\n", tiers(true), "strength: pass", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := filepath.Join(t.TempDir(), "review-policy.json")
			if err := os.WriteFile(policy, []byte(tc.policy), 0o600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			g := &gateRun{out: &out, opts: GateOptions{PolicyPath: policy}}
			if _, err := g.reviewLines(gatePull{Body: tc.body}); err != nil {
				t.Fatalf("reviewLines: %v", err)
			}
			if g.findings != tc.findings || !strings.Contains(out.String(), tc.says) {
				t.Fatalf("%d findings, want %d naming %q:\n%s", g.findings, tc.findings, tc.says, out.String())
			}
		})
	}
	runs, err := Implementers("Summary.\nimplemented-by: claude (sonnet, low), `Codex` (gpt-6-astra, high)\n")
	if err != nil || len(runs) != 2 || runs[1] != (Run{Provider: "codex", Model: "gpt-6-astra", Effort: "high"}) {
		t.Fatalf("Implementers = %+v, %v; want claude and codex runs", runs, err)
	}
	for _, body := range []string{
		"implemented-by: claude (opus, high) after codex\n",
		"implemented-by: claude (sonnet, low), codex ()\n",
		"implemented-by: claude (sonnet, low), codex (   )\n",
		"implemented-by: claude (sonnet, low), codex (,)\n",
	} {
		if runs, err := Implementers(body); err == nil || !strings.Contains(err.Error(), "names codex with no") {
			t.Fatalf("Implementers(%q) = %+v, %v; want an error naming codex", body, runs, err)
		}
	}
}

// TestGateBotAuthor runs reviewLines in process over bot or not, line or none,
// policy or none and cross_provider on or off: a bot is excused only from
// carrying an implemented-by: line, and a line that is there is judged as for
// any author (#456). Examples suffice: the inputs are four booleans, each
// combination that changes the outcome is a row.
//
// spec: model-review / Bot-authored pull requests
func TestGateBotAuthor(t *testing.T) {
	tiers := func(cross bool) string {
		return fmt.Sprintf(`{"version":1,
"model_tiers":{"frontier":["claude:opus","codex:gpt-6-astra"],"light":["claude:haiku"]},
"effort_bands":{"claude":{"low":["low"],"high":["high"]},"codex":{"high":["high"]},"gemini":{"high":["high"]}},
"cross_provider":%t}`, cross)
	}
	const (
		weak    = "implemented-by: claude (opus, high)\nreviewed-by: claude (haiku, low)\n"
		noImpl  = "reviewed-by: codex (gpt-6-astra, high)\n"
		skipped = "strength: skipped: pull request by a bot names no implemented-by: line"
	)
	for _, tc := range []struct {
		name, body, policy, says string
		bot                      bool
		findings                 int
	}{
		{"bot weaker reviewer", weak, tiers(false), "reviewer claude (haiku, low) is light tier, weaker than implementer claude (opus, high) at frontier tier", true, 1},
		{"bot same agent under cross_provider", weak, tiers(true), "the reviewed-by: line names claude, which the implemented-by: line names; another agent (codex or gemini) reviews", true, 1},
		{"bot line without a model", "implemented-by: claude\n" + noImpl, tiers(false), "the implemented-by: line must name the implementing model", true, 1},
		{"bot line without a model, no policy", "implemented-by: claude\n" + noImpl, "", "the implemented-by: line must name the implementing model", true, 1},
		{"bot two lines", "implemented-by: claude (opus, high)\nimplemented-by: codex (gpt-6-astra, high)\n" + noImpl, "", "2 lines start implemented-by:", true, 1},
		{"bot no line under a policy", noImpl, tiers(true), skipped, true, 0},
		{"bot no line, no policy", noImpl, "", "", true, 0},
		{"person no line", noImpl, tiers(false), "no line starts implemented-by:", false, 1},
		{"person weaker reviewer", weak, tiers(false), "weaker than implementer claude (opus, high)", false, 1},
		{"bot stronger reviewer passes", "implemented-by: claude (opus, high)\n" + noImpl, tiers(true), "strength: pass", true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "review-policy.json")
			if tc.policy != "" {
				if err := os.WriteFile(path, []byte(tc.policy), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			g := &gateRun{out: &out, opts: GateOptions{PolicyPath: path}}
			if _, err := g.reviewLines(gatePull{Bot: tc.bot, Body: tc.body}); err != nil {
				t.Fatalf("reviewLines: %v", err)
			}
			if g.findings != tc.findings || !strings.Contains(out.String(), tc.says) {
				t.Fatalf("%d findings, want %d naming %q:\n%s", g.findings, tc.findings, tc.says, out.String())
			}
			if tc.policy == "" && strings.Contains(out.String(), "strength:") {
				t.Fatalf("no policy, yet a strength line:\n%s", out.String())
			}
			if (tc.name == "bot no line under a policy") != strings.Contains(out.String(), skipped) {
				t.Fatalf("skipped note printed %v, want only for a bot with no line under a policy:\n%s", strings.Contains(out.String(), skipped), out.String())
			}
		})
	}
}

// spec: harness / Gate verdicts are bound to the event head
func TestGateEventHead(t *testing.T) {
	// #593: right after a push the forge can still report the previous head,
	// whose file list and changed_files agree. A documents-only view of the old
	// head must not pass the probe or the merge check started for the new one.
	pullRead := fmt.Sprintf("api repos/{owner}/{repo}/pulls/%d", gatePR)
	for _, tc := range []struct {
		name     string
		head     string
		awaiting bool
		code     int
		line     string
		reads    int // GitHub pull request reads
	}{
		{name: "check at the event head", head: shaA, code: 0, line: "is documents only", reads: 1},
		{name: "probe at the event head", head: shaA, awaiting: true, code: 0, line: "awaiting=false", reads: 1},
		{name: "check while the forge shows another head", head: shaContent, code: 2, line: "is at head " + shaA + ", not " + shaContent, reads: 4},
		{name: "probe while the forge shows another head", head: shaContent, awaiting: true, code: 2, line: "is at head " + shaA + ", not " + shaContent, reads: 4},
		{name: "event head not a full sha", head: shaContent[:7], code: 2, line: "is not a full lowercase 40-hex commit sha", reads: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := healthyWorld()
			// Documents only: the false pass #593 is about.
			w.files, w.commits[0].files = []string{"docs/a.md"}, []string{"docs/a.md"}
			w.eventHead, w.awaiting = tc.head, tc.awaiting
			gh := w
			gh.calls = map[string]int{}
			code, out := runGitHub(t, gh)
			if code != tc.code || !strings.Contains(out, tc.line) || (tc.code != 0 && (strings.Contains(out, "documents only") || strings.Contains(out, "awaiting="))) {
				t.Errorf("github: exit %d, want %d naming %q and no verdict:\n%s", code, tc.code, tc.line, out)
			}
			if gh.calls[pullRead] != tc.reads {
				t.Errorf("github: pull request read %d times, want %d", gh.calls[pullRead], tc.reads)
			}
			code, out = runGitea(t, w)
			if code != tc.code || !strings.Contains(out, tc.line) || (tc.code != 0 && (strings.Contains(out, "documents only") || strings.Contains(out, "awaiting="))) {
				t.Errorf("gitea: exit %d, want %d naming %q and no verdict:\n%s", code, tc.code, tc.line, out)
			}
		})
	}
}

// spec: model-review / Review record run and the Claude review-pr adapter
func TestIsDocument(t *testing.T) {
	// The oracle is the Requirement's list (#606): agent instruction files are code wherever the .md suffix
	// would call them documents; every other .md, and openspec/ .yml, .yaml and .json, is a document.
	for name, want := range map[string]bool{
		"AGENTS.md":                         false,
		"CLAUDE.md":                         false,
		"docs/sub/AGENTS.md":                false,
		"internal/x/CLAUDE.md":              false,
		".agents/protocol.md":               false,
		".agents/rules-index.md":            false,
		".agents/skills/handoff/SKILL.md":   false,
		".claude/skills/handoff/SKILL.md":   false,
		".agents/skills/review-pr/SKILL.md": false,
		".claude/skills/review-pr/SKILL.md": false,
		".agents/contracts/reviewer.md":     false,
		".claude/agents/dev.md":             false,
		"main.go":                           false,
		"openspec/changes/x/run.sh":         false,
		"docs/daily-use.md":                 true,
		".agents/README.md":                 true,
		"README.md":                         true,
		"NOTAGENTS.md":                      true,
		"docs/protocol.md":                  true,
		"openspec/config.yaml":              true,
		"openspec/changes/x/proposal.md":    true,
	} {
		if got := IsDocument(name); got != want {
			t.Errorf("IsDocument(%q) = %t, want %t", name, got, want)
		}
	}
}

// spec: harness / Merge gate judges only the default branch
func TestGateBaseShape(t *testing.T) {
	// R1 on #626: a pull request whose base.ref or base.repo.default_branch is
	// absent, null or empty is unavailable (exit 2) on both forges, in the full
	// check and in the awaiting probe, which share the pull request read; the
	// shape message shows the refusal came from that read, before any rule read.
	const shape = "base.ref, base.repo.default_branch or user.type is missing"
	repo := func(def any) map[string]any { return map[string]any{"default_branch": def} }
	for _, tc := range []struct {
		name string
		set  func(w *gateWorld)
	}{
		{"base omitted", func(w *gateWorld) { w.omitBase = true }},
		{"base null", func(w *gateWorld) { w.pullBase = json.RawMessage("null") }},
		{"base empty object", func(w *gateWorld) { w.pullBase = map[string]any{} }},
		{"ref omitted", func(w *gateWorld) { w.pullBase = map[string]any{"repo": repo("main")} }},
		{"ref null", func(w *gateWorld) { w.pullBase = map[string]any{"ref": nil, "repo": repo("main")} }},
		{"ref empty", func(w *gateWorld) { w.pullBase = map[string]any{"ref": "", "repo": repo("main")} }},
		{"repo omitted", func(w *gateWorld) { w.pullBase = map[string]any{"ref": "main"} }},
		{"repo null", func(w *gateWorld) { w.pullBase = map[string]any{"ref": "main", "repo": nil} }},
		{"default_branch omitted", func(w *gateWorld) { w.pullBase = map[string]any{"ref": "main", "repo": map[string]any{}} }},
		{"default_branch null", func(w *gateWorld) { w.pullBase = map[string]any{"ref": "main", "repo": repo(nil)} }},
		{"default_branch empty", func(w *gateWorld) { w.pullBase = map[string]any{"ref": "main", "repo": repo("")} }},
		{"both empty", func(w *gateWorld) { w.pullBase = map[string]any{"ref": "", "repo": repo("")} }},
	} {
		for _, awaiting := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s awaiting=%t", tc.name, awaiting), func(t *testing.T) {
				w := healthyWorld()
				w.awaiting = awaiting
				tc.set(&w)
				for forge, run := range map[string]func(*testing.T, gateWorld) (int, string){"github": runGitHub, "gitea": runGitea} {
					code, out := run(t, w)
					if code != 2 || !strings.Contains(out, shape) || strings.Contains(out, "awaiting=") {
						t.Errorf("%s: exit %d, want 2 with %q and no awaiting= answer:\n%s", forge, code, shape, out)
					}
				}
			})
		}
	}
}
