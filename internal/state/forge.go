package state

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/c360studio/ateam/internal/review"
	"github.com/c360studio/ateam/internal/testspec"
)

// ForgeProvider identifies the issue/PR hosting provider.
type ForgeProvider string

// Supported forge providers.
const (
	ForgeGitHub ForgeProvider = "github"
	ForgeGitea  ForgeProvider = "gitea"
	ForgeLocal  ForgeProvider = "local"
)

// ForgeConfig holds resolved repository forge connection metadata.
type ForgeConfig struct {
	Provider ForgeProvider `json:"provider"`
	BaseURL  string        `json:"base_url,omitempty"`
	Owner    string        `json:"owner,omitempty"`
	Repo     string        `json:"repo,omitempty"`
}

// ForgeSnapshot is a forge configuration set aside while a committed list replaces it (#333).
type ForgeSnapshot struct {
	Forge  ForgeConfig   `json:"forge"`
	Forges []ForgeConfig `json:"forges,omitempty"`
}

// StandardLabels defines the canonical SemEngine/ATeam workflow labels seeded by ateam init.
var StandardLabels = []struct {
	Name        string
	Color       string
	Description string
}{
	{Name: "type:epic", Color: "5319e7", Description: "Tracking epic issue"},
	{Name: "status:needs-decision", Color: "d93f0b", Description: "Awaiting owner architectural or scope decision"},
	{Name: "status:blocked", Color: "b60205", Description: "Blocked by another issue, PR, or external dependency"},
	{Name: "class:flake", Color: "fbca04", Description: "Known test flake that blocks merges until resolved"},
}

// DetectForge determines whether a repo uses GitHub, Gitea, or local state. The detection lives in internal/review
// (review.DetectForge), a gate path, because the merge check picks its forge with it (#607).
func DetectForge(_ context.Context, _ string, remoteURL string) ForgeConfig {
	cfg := review.DetectForge(remoteURL)
	return ForgeConfig{Provider: ForgeProvider(cfg.Provider), BaseURL: cfg.BaseURL, Owner: cfg.Owner, Repo: cfg.Repo}
}

// ParseGitRemote extracts host, owner, and repo name from SSH or HTTPS git remote URLs (review.ParseGitRemote).
func ParseGitRemote(remoteURL string) (host, owner, repo string) {
	return review.ParseGitRemote(remoteURL)
}

// MergeConfiguredForges combines the primary detected forge with any saved forge configs without duplicating providers.
func MergeConfiguredForges(primary ForgeConfig, saved []ForgeConfig) []ForgeConfig {
	var out []ForgeConfig
	seen := make(map[ForgeProvider]int)

	add := func(cfg ForgeConfig) {
		p := ForgeProvider(strings.ToLower(strings.TrimSpace(string(cfg.Provider))))
		if p != ForgeGitHub && p != ForgeGitea {
			return
		}
		cfg.Provider = p
		cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
		cfg.Owner = strings.TrimSpace(cfg.Owner)
		cfg.Repo = strings.TrimSpace(cfg.Repo)
		if cfg.Provider == ForgeGitHub && cfg.BaseURL == "" {
			cfg.BaseURL = "https://api.github.com"
		}
		if idx, ok := seen[p]; ok {
			if cfg.Owner != "" && cfg.Repo != "" {
				out[idx] = cfg
			}
			return
		}
		seen[p] = len(out)
		out = append(out, cfg)
	}

	add(primary)
	for _, s := range saved {
		add(s)
	}
	return out
}

// normalizeForgeConfig validates persisted settings before they can select a remote target.
func normalizeForgeConfig(cfg ForgeConfig) (ForgeConfig, error) {
	cfg.Provider = ForgeProvider(strings.ToLower(strings.TrimSpace(string(cfg.Provider))))
	if cfg.Provider != ForgeGitHub && cfg.Provider != ForgeGitea {
		return ForgeConfig{}, fmt.Errorf("forge provider must be github or gitea")
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	cfg.Owner = strings.TrimSpace(cfg.Owner)
	cfg.Repo = strings.TrimSpace(cfg.Repo)
	for _, component := range []string{cfg.Owner, cfg.Repo} {
		if component == "" || component == "." || component == ".." || !forgePathComponent.MatchString(component) {
			return ForgeConfig{}, fmt.Errorf("forge owner and repo must be nonempty path components containing letters, digits, dot, underscore or hyphen")
		}
	}
	if cfg.Provider == ForgeGitHub && cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.github.com"
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(cfg.BaseURL, "#") {
		return ForgeConfig{}, fmt.Errorf("forge base_url must be an HTTP(S) URL without credentials, query or fragment")
	}
	if cfg.Provider == ForgeGitHub && cfg.BaseURL != "https://api.github.com" {
		return ForgeConfig{}, fmt.Errorf("custom GitHub API URLs are not supported")
	}
	return cfg, nil
}

// giteaTarget validates cfg as the target of a Gitea request. Every Gitea send goes through it. The address check is
// not in normalizeForgeConfig, which parses the committed list: refusing the list there makes the settings file
// invalid, and sync and handoff would fall back to origin and send it the token (#823 D4).
func giteaTarget(cfg ForgeConfig) (ForgeConfig, error) {
	if err := review.UnnamedRepository(cfg.Owner, cfg.Repo); err != nil {
		return ForgeConfig{}, err
	}
	cfg, err := normalizeForgeConfig(cfg)
	if err != nil {
		return ForgeConfig{}, err
	}
	return cfg, review.CheckGiteaAddress(cfg.BaseURL)
}

var forgePathComponent = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// SyncForgeBoard fetches issues and PR claims from GitHub or Gitea and converts them into BoardCards.
func SyncForgeBoard(ctx context.Context, root string, cfg ForgeConfig) ([]BoardCard, error) {
	var cards []BoardCard
	var err error
	switch cfg.Provider {
	case ForgeGitea:
		cards, err = syncGiteaBoard(ctx, root, cfg)
	case ForgeGitHub:
		cards, err = syncGitHubBoard(ctx, root, cfg)
	default:
		return nil, nil
	}
	// A record's model and effort reach pickup and session-start, so only the
	// checkout's policy spelling of them is cached (#295); without a readable
	// policy they are all unlisted.
	var policy review.Policy
	if data, readErr := os.ReadFile(filepath.Join(root, ".agents", "review-policy.json")); readErr == nil {
		if p, parseErr := review.ParsePolicy(data); parseErr == nil {
			policy = p
		}
	}
	for i := range cards {
		if cards[i].Review != nil {
			rec := policy.Canonical(*cards[i].Review)
			cards[i].Review = &rec
		}
		for j := range cards[i].Rejections {
			cards[i].Rejections[j].RecordComment = policy.Canonical(cards[i].Rejections[j].RecordComment)
		}
	}
	return cards, err
}

type forgeIssuePayload struct {
	Number        int    `json:"number"`
	Title         string `json:"title"`
	Body          string `json:"body,omitempty"`
	State         string `json:"state"`
	HTMLURL       string `json:"html_url"`
	URL           string `json:"url"`
	Draft         bool   `json:"draft"`
	Merged        bool   `json:"merged,omitempty"`
	MergedAt      string `json:"mergedAt,omitempty"`
	GiteaMergedAt string `json:"merged_at,omitempty"`
	HeadRef       string `json:"headRefName"`
	HeadRefOid    string `json:"headRefOid,omitempty"`
	Labels        []struct {
		Name string `json:"name"`
	} `json:"labels"`
	Milestone *struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"milestone"`
	PullRequest *struct {
		Draft  bool `json:"draft"`
		Merged bool `json:"merged,omitempty"`
	} `json:"pull_request,omitempty"`
	Head *struct {
		Ref string `json:"ref"`
		SHA string `json:"sha,omitempty"`
	} `json:"head,omitempty"`
	Comments      json.RawMessage `json:"comments,omitempty"`
	CommentBodies []string        `json:"-"`
	// CommentsUnread marks an item whose comments the sync could not read in full: an issue's Depends on: lines are
	// unknown, and a PR keeps the review fields the cache already holds (#611).
	CommentsUnread bool `json:"-"`
	// Review, ReviewURL and HandoffURL are filled only for an open PR whose branch has a local worktree.
	Review         *review.RecordComment `json:"-"`
	ReviewURL      string                `json:"-"`
	HandoffURL     string                `json:"-"`
	Rejections     []ReviewRound         `json:"-"`
	RoundsContinue int                   `json:"-"`
	// GateApprovedSHA and Rulings come from the same PR comments read (#741); IssueComments holds an open Gitea
	// issue's comments, which arrive outside Comments.
	GateApprovedSHA string         `json:"-"`
	Rulings         []Ruling       `json:"-"`
	IssueComments   []forgeComment `json:"-"`
}

// forgeComment is one issue or PR comment: gh names its link url, Gitea html_url.
type forgeComment struct {
	Body    string `json:"body"`
	URL     string `json:"url"`
	HTMLURL string `json:"html_url"`
	// CreatedAt is gh's name for when the comment was posted, GiteaCreatedAt Gitea's.
	CreatedAt      time.Time `json:"createdAt,omitzero"`
	GiteaCreatedAt time.Time `json:"created_at,omitzero"`
}

func (c forgeComment) created() time.Time {
	if !c.CreatedAt.IsZero() {
		return c.CreatedAt
	}
	return c.GiteaCreatedAt
}

func (c forgeComment) link() string {
	if c.HTMLURL != "" {
		return c.HTMLURL
	}
	return c.URL
}

// setPRComments fills the review record and the record and handoff-block comment links from a PR's comments,
// oldest first.
func (it *forgeIssuePayload) setPRComments(comments []forgeComment) {
	it.Review, it.ReviewURL = latestReview(comments)
	it.Rejections, it.RoundsContinue = reviewRounds(comments)
	it.GateApprovedSHA = gateApprovedSHA(comments)
	it.Rulings = judgeRulings(comments)
	for i := len(comments) - 1; i >= 0; i-- {
		if isHandoffComment(comments[i].Body) {
			it.HandoffURL = comments[i].link()
			return
		}
	}
}

// isHandoffComment reports whether a comment body is a FormatFiveFieldPrompt block.
func isHandoffComment(body string) bool {
	body = strings.ReplaceAll(strings.TrimSpace(body), "\r\n", "\n")
	return strings.HasPrefix(body, "Goal: ") && strings.Contains(body, "\nChecks to run: ")
}

// worktreeBranches lists the branches checked out in root's worktrees: the PRs
// whose review record a sync fetches, so the cost follows this machine's open
// work, not the repository's (#295).
func worktreeBranches(ctx context.Context, root string) map[string]bool {
	branches := map[string]bool{}
	for _, wt := range parseWorktrees(runGitOutput(ctx, root, "worktree", "list", "--porcelain")) {
		if b := strings.TrimSpace(wt.Branch); b != "" {
			branches[b] = true
		}
	}
	return branches
}

// latestReview returns the newest review record among comments, oldest
// first, as the merge check keeps the latest, and its link; nil when none is a record.
func latestReview(comments []forgeComment) (*review.RecordComment, string) {
	for i := len(comments) - 1; i >= 0; i-- {
		if rec, ok := review.ParseRecordComment(comments[i].Body); ok {
			return &rec, comments[i].link()
		}
	}
	return nil, ""
}

// RoundsContinuePrefix starts the PR comment line by which the owner, or a judge the coordinator started, lets one
// more review round follow the REQUEST CHANGES record it counts (#411).
const RoundsContinuePrefix = "review-rounds-continue:"

// reviewRounds returns the REQUEST CHANGES records among comments, oldest first, and the count the newest unfenced
// review-rounds-continue: line names, 0 when none does. A review record's own lines never count: a reviewer does not
// lift the stop on its own rounds.
func reviewRounds(comments []forgeComment) ([]ReviewRound, int) {
	var rounds []ReviewRound
	allowed := 0
	for _, c := range comments {
		if rec, ok := review.ParseRecordComment(c.Body); ok {
			if rec.Verdict == "REQUEST CHANGES" {
				rounds = append(rounds, ReviewRound{RecordComment: rec, URL: c.link()})
			}
			continue
		}
		testspec.EachUnfencedLine(c.Body, func(line string) {
			t := strings.TrimSpace(line)
			if len(t) < len(RoundsContinuePrefix) || !strings.EqualFold(t[:len(RoundsContinuePrefix)], RoundsContinuePrefix) {
				return
			}
			if n, err := strconv.Atoi(strings.TrimSpace(t[len(RoundsContinuePrefix):])); err == nil && n > 0 {
				allowed = n
			}
		})
	}
	return rounds, allowed
}

// issueCommentList decodes gh's comment list, nil for a count or anything else.
func issueCommentList(raw json.RawMessage) []forgeComment {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil
	}
	var list []forgeComment
	if json.Unmarshal(trimmed, &list) != nil {
		return nil
	}
	return list
}

func parseIssueComments(raw json.RawMessage) ([]string, int) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil, 0
	}
	if trimmed[0] == '[' {
		var list []struct {
			Body string `json:"body"`
		}
		if err := json.Unmarshal(trimmed, &list); err == nil {
			out := make([]string, 0, len(list))
			for _, c := range list {
				out = append(out, c.Body)
			}
			return out, len(out)
		}
	}
	var count int
	if err := json.Unmarshal(trimmed, &count); err == nil {
		return nil, count
	}
	return nil, 0
}

func syncGiteaBoard(ctx context.Context, root string, cfg ForgeConfig) ([]BoardCard, error) {
	if cfg.BaseURL != "" || cfg.Owner != "" || cfg.Repo != "" {
		validated, err := giteaTarget(cfg)
		if err != nil {
			return nil, err
		}
		return fetchGiteaRESTCards(ctx, root, validated)
	}
	// ateam does not read the tea CLI: its JSON is table text, not the API payload (#508).
	return nil, errors.New("gitea sync needs a target: a Gitea git remote, GITEA_URL with a parseable remote, or saved forge settings naming base_url, owner and repo")
}

func fetchGiteaRESTCards(ctx context.Context, root string, cfg ForgeConfig) ([]BoardCard, error) {
	client := &http.Client{Timeout: 3 * time.Second}
	token := giteaToken(ReadToken())
	baseURL := strings.TrimRight(cfg.BaseURL, "/")

	repoAPI := fmt.Sprintf("%s/api/v1/repos/%s/%s", baseURL, cfg.Owner, cfg.Repo)
	endpoints := []struct {
		path string
		// closedSort orders the capped closed page; the issues endpoint has no sort parameter, so closed issues stay newest-created first.
		closedSort string
		isPR       bool
	}{
		{path: repoAPI + "/issues?type=issues"},
		{path: repoAPI + "/pulls", closedSort: "&sort=recentupdate", isPR: true},
	}
	// Open work is paged to exhaustion in creation order, so an item updated mid-paging cannot jump to a page already
	// read. An item that closes mid-paging still shifts later items up a page, so one of them can be missed until the
	// next sync (#162). Closed work is capped at closedItemCap.
	opens := make([][]forgeIssuePayload, len(endpoints))
	closeds := make([][]forgeIssuePayload, len(endpoints))
	var fetches []func(context.Context) error
	for i, endpoint := range endpoints {
		fetches = append(fetches,
			func(ctx context.Context) error {
				items, err := fetchGiteaPages(ctx, client, token, endpoint.path+queryJoin(endpoint.path)+"state=open")
				opens[i] = items
				return err
			},
			func(ctx context.Context) error {
				items, err := fetchGiteaPage(ctx, client, token, fmt.Sprintf("%s%sstate=closed&limit=%d%s", endpoint.path, queryJoin(endpoint.path), closedItemCap, endpoint.closedSort))
				closeds[i] = items
				return err
			})
	}
	if err := runConcurrently(ctx, fetches...); err != nil {
		return nil, err
	}

	merged := make([][]forgeIssuePayload, len(endpoints))
	var wg sync.WaitGroup
	slots := make(chan struct{}, giteaCommentFetchLimit)
	branches := worktreeBranches(ctx, root)
	for i, endpoint := range endpoints {
		merged[i] = mergeOpenClosed(opens[i], closeds[i])
		if endpoint.isPR {
			// Gitea serves a pull request's comments on the issue comments URL.
			for j := range merged[i] {
				item := &merged[i][j]
				if !strings.EqualFold(item.State, "open") || item.Head == nil || !branches[item.Head.Ref] {
					continue
				}
				commentsURL := fmt.Sprintf("%s/issues/%d/comments", repoAPI, item.Number)
				_, count := parseIssueComments(item.Comments)
				wg.Go(func() {
					slots <- struct{}{}
					defer func() { <-slots }()
					// One unpaged call returns only the server's first page, so a long PR would hide its newest
					// records and rejections (#411); without a comment count, keep that one call.
					if count == 0 {
						comments := fetchGiteaIssueComments(ctx, client, token, commentsURL)
						item.CommentsUnread = comments == nil
						item.setPRComments(comments)
						return
					}
					comments, complete := fetchGiteaAllIssueComments(ctx, client, token, commentsURL, count)
					// A short read could drop a REQUEST CHANGES record, so the cached review fields stand (#611).
					item.CommentsUnread = !complete
					item.setPRComments(comments)
				})
			}
			continue
		}
		for j := range merged[i] {
			item := &merged[i][j]
			_, count := parseIssueComments(item.Comments)
			if count == 0 {
				continue
			}
			commentsURL := fmt.Sprintf("%s/issues/%d/comments", repoAPI, item.Number)
			wg.Go(func() {
				slots <- struct{}{}
				defer func() { <-slots }()
				comments, complete := fetchGiteaAllIssueComments(ctx, client, token, commentsURL, count)
				// A failed or short read leaves Depends on: lines unknown, and next must not hand out the issue (D5).
				item.CommentsUnread = !complete
				for _, c := range comments {
					item.CommentBodies = append(item.CommentBodies, c.Body)
				}
				item.IssueComments = comments
			})
		}
	}
	wg.Wait()

	var all []BoardCard
	for i, endpoint := range endpoints {
		for _, item := range merged[i] {
			all = append(all, mapForgeItemToCard(item, endpoint.isPR, "gitea"))
		}
	}
	return all, nil
}

// giteaCommentFetchLimit caps concurrent per-issue comment fetches: one at a time could spend the 3s pickup budget on a
// repository with many discussed issues, and one request per issue at once could flood a small Gitea server (#162).
const giteaCommentFetchLimit = 8

// closedItemCap is how many of the most recently updated closed issues and pull requests a forge sync keeps; open items are never capped.
const closedItemCap = 50

// giteaPageSize is the limit asked for per open-list page; the server may clamp it lower ([api] MAX_RESPONSE_ITEMS).
const giteaPageSize = 50

func queryJoin(path string) string {
	if strings.Contains(path, "?") {
		return "&"
	}
	return "?"
}

// runConcurrently runs every fn at once, joins them all, and returns the first failure; that failure cancels the others' context.
func runConcurrently(ctx context.Context, fns ...func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg    sync.WaitGroup
		once  sync.Once
		first error
	)
	for _, fn := range fns {
		wg.Go(func() {
			if err := fn(ctx); err != nil {
				once.Do(func() {
					first = err
					cancel()
				})
			}
		})
	}
	wg.Wait()
	return first
}

// mergeOpenClosed keeps one item per number. The closed copy wins: an item listed in both was closed between the two reads.
func mergeOpenClosed(open, closed []forgeIssuePayload) []forgeIssuePayload {
	isClosed := make(map[int]bool, len(closed))
	for _, it := range closed {
		isClosed[it.Number] = true
	}
	merged := make([]forgeIssuePayload, 0, len(open)+len(closed))
	for _, it := range open {
		if !isClosed[it.Number] {
			merged = append(merged, it)
		}
	}
	return append(merged, closed...)
}

// fetchGiteaPages reads an open-state listing page by page. It stops on an empty page, not a short one, because the
// server may clamp the page size; it also stops on a page that adds no new numbers, in case the server ignores page.
func fetchGiteaPages(ctx context.Context, client *http.Client, token, base string) ([]forgeIssuePayload, error) {
	var all []forgeIssuePayload
	seen := make(map[int]bool)
	for page := 1; ; page++ {
		items, err := fetchGiteaPage(ctx, client, token, fmt.Sprintf("%s&page=%d&limit=%d", base, page, giteaPageSize))
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return all, nil
		}
		added := 0
		for _, it := range items {
			if !seen[it.Number] {
				seen[it.Number] = true
				all = append(all, it)
				added++
			}
		}
		if added == 0 {
			return all, nil
		}
	}
}

func fetchGiteaPage(ctx context.Context, client *http.Client, token, path string) ([]forgeIssuePayload, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "token "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("gitea API %s returned %d", path, resp.StatusCode)
	}
	var items []forgeIssuePayload
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func fetchGiteaIssueComments(ctx context.Context, client *http.Client, token, commentsURL string) []forgeComment {
	cctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, commentsURL, nil)
	if err != nil {
		return nil
	}
	if token != "" {
		req.Header.Set("Authorization", "token "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil
	}
	var comments []forgeComment
	if json.Unmarshal(raw, &comments) != nil {
		return nil
	}
	return comments
}

// giteaCommentPageLimit is the page size asked for; a server with a lower MAX_RESPONSE_ITEMS returns fewer, which the
// loop tolerates by paging until it holds want comments or a page comes back empty.
const giteaCommentPageLimit = 50

// fetchGiteaAllIssueComments pages an issue's comments until it holds want of them. complete is false when a page
// fails or the pages run out first, so a Depends on: line on an unread page cannot go missing silently.
func fetchGiteaAllIssueComments(ctx context.Context, client *http.Client, token, commentsURL string, want int) ([]forgeComment, bool) {
	var all []forgeComment
	for page := 1; len(all) < want; page++ {
		got := fetchGiteaIssueComments(ctx, client, token, fmt.Sprintf("%s?page=%d&limit=%d", commentsURL, page, giteaCommentPageLimit))
		if got == nil {
			return all, false
		}
		if len(got) == 0 {
			return all, false
		}
		all = append(all, got...)
	}
	return all, true
}

// ghCommentTimeout bounds a comments call when the caller set no deadline. A variable so a test can prove comment
// expansion without racing the bound on a loaded machine (#188).
var ghCommentTimeout = 5 * time.Second

// ghIssueCommentTimeout caps the open-issues-with-comments call, and bounds it when the caller set no deadline. A
// variable so a test can prove comment expansion without racing the bound (#188).
// shortcut: one call within 10s covers about 180 open issues at semengine's density (103 issues took 4.0 to 5.9s on 2026-12-10, #778), keep the last good read of an issue whose updatedAt has not changed when the call nears 10s.
var ghIssueCommentTimeout = 10 * time.Second

// ghIssueCommentBudget is the sub-timeout for the open-issues-with-comments call: two thirds of any parent deadline,
// so the comment-free fallback (about 0.7s) keeps the other third, and never more than ghIssueCommentTimeout, so a hung
// call under `ateam state sync`'s 20s still falls back within 10s. The best-effort refresh's 10s per forge gives it about
// 6.7s, enough for semengine's 5.9s call that ghCommentBudget's 5s cut off (#778).
func ghIssueCommentBudget(ctx context.Context) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return ghIssueCommentTimeout
	}
	return min(time.Until(deadline)*2/3, ghIssueCommentTimeout)
}

// ghListCommentCap is how many comments per issue gh issue list --json comments returns at most (its GraphQL query
// asks for the first 100; gh 2.97.0 gave 100 for an issue gh issue view gave 231).
const ghListCommentCap = 100

// ghCommentBudget is the sub-timeout for each open PR's comments call: half of any parent deadline, and never more
// than ghCommentTimeout, so a hung call under a long deadline (`ateam state sync`'s 20s) still gives up within 5s. The
// open-issues call has its own ghIssueCommentBudget (#778); the 750ms cap before #162 cut off a 0.8s call.
func ghCommentBudget(ctx context.Context) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return ghCommentTimeout
	}
	return min(time.Until(deadline)/2, ghCommentTimeout)
}

// ghRepoArgs is the --repo a gh call needs to reach the configured repository rather than the checkout's remote;
// none when the configuration names no repository.
func ghRepoArgs(cfg ForgeConfig) ([]string, error) {
	if cfg.Owner == "" && cfg.Repo == "" && cfg.BaseURL == "" {
		return nil, nil
	}
	if err := review.UnnamedRepository(cfg.Owner, cfg.Repo); err != nil {
		return nil, err
	}
	validated, err := normalizeForgeConfig(cfg)
	if err != nil {
		return nil, err
	}
	return []string{"--repo", "github.com/" + validated.Owner + "/" + validated.Repo}, nil
}

func syncGitHubBoard(ctx context.Context, root string, cfg ForgeConfig) ([]BoardCard, error) {
	repoArgs, err := ghRepoArgs(cfg)
	if err != nil {
		return nil, err
	}
	if _, err := exec.LookPath("gh"); err != nil {
		return nil, fmt.Errorf("gh CLI not found")
	}
	var cards []BoardCard

	// G-06: Attempt issue fetch with comments under a bounded sub-timeout, leaving the rest for the comment-free fallback.
	issueTimeout := ghIssueCommentBudget(ctx)
	// shortcut: open lists stop at 1000 items with no caveat, page them or record a sync caveat when a repo nears 1000 open issues or PRs.
	const openLimit = "1000"
	closedLimit := strconv.Itoa(closedItemCap)
	// Closed lists are ordered by last update, so an old item that just closed or merged stays inside the cap. They come
	// from GitHub search, whose index lags: a just-merged PR can be missing for a sync, labelling its worktree `no PR`.
	const closedSort = "sort:updated-desc"
	ghList := func(ctx context.Context, timeout time.Duration, args ...string) ([]byte, error) {
		cctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		cmd := ghCommand(cctx, ReadToken(), append(args, repoArgs...)...)
		cmd.Dir = root
		cmd.WaitDelay = 100 * time.Millisecond
		return cmd.Output()
	}
	type ghPR struct {
		forgeIssuePayload
		IsDraft bool `json:"isDraft"`
	}
	const prFields = "number,title,state,isDraft,headRefName,headRefOid,mergedAt,labels,url,body"
	var openIssues, closedIssues []forgeIssuePayload
	var openPRs, closedPRs []ghPR
	// The four lists run at once, so the sync costs the slowest call rather than the sum (the pickup budget is 10s per forge).
	err = runConcurrently(ctx,
		func(ctx context.Context) error {
			out, err := ghList(ctx, issueTimeout, "issue", "list", "--state", "open", "--limit", openLimit, "--json", "number,title,state,labels,milestone,url,body,comments")
			commentsUnread := false
			if err != nil {
				out, err = ghList(ctx, 10*time.Second, "issue", "list", "--state", "open", "--limit", openLimit, "--json", "number,title,state,labels,milestone,url,body")
				if err != nil {
					return fmt.Errorf("gh issue list failed: %w", err)
				}
				commentsUnread = true
			}
			if err := json.Unmarshal(out, &openIssues); err != nil {
				return fmt.Errorf("parse gh issue list JSON: %w", err)
			}
			for i := range openIssues {
				// gh issue list returns at most an issue's first ghListCommentCap comments, so a full list may have
				// dropped a later Depends on: line, and next must not hand out the issue (#472). Exactly the cap is
				// counted too: the list cannot tell it from more.
				_, count := parseIssueComments(openIssues[i].Comments)
				openIssues[i].CommentsUnread = commentsUnread || count >= ghListCommentCap
			}
			return nil
		},
		// Closed issues skip comment expansion: their decision summaries are not needed.
		func(ctx context.Context) error {
			out, err := ghList(ctx, 10*time.Second, "issue", "list", "--state", "closed", "--limit", closedLimit, "--search", closedSort, "--json", "number,title,state,labels,milestone,url,body")
			if err != nil {
				return fmt.Errorf("gh issue list failed: %w", err)
			}
			if err := json.Unmarshal(out, &closedIssues); err != nil {
				return fmt.Errorf("parse gh issue list JSON: %w", err)
			}
			return nil
		},
		func(ctx context.Context) error {
			out, err := ghList(ctx, 10*time.Second, "pr", "list", "--state", "open", "--limit", openLimit, "--json", prFields)
			if err != nil {
				return fmt.Errorf("gh pr list failed: %w", err)
			}
			if err := json.Unmarshal(out, &openPRs); err != nil {
				return fmt.Errorf("parse gh pr list JSON: %w", err)
			}
			return nil
		},
		func(ctx context.Context) error {
			out, err := ghList(ctx, 10*time.Second, "pr", "list", "--state", "closed", "--limit", closedLimit, "--search", closedSort, "--json", prFields)
			if err != nil {
				return fmt.Errorf("gh pr list failed: %w", err)
			}
			if err := json.Unmarshal(out, &closedPRs); err != nil {
				return fmt.Errorf("parse gh pr list JSON: %w", err)
			}
			return nil
		},
	)
	if err != nil {
		return nil, err
	}
	// Review records: one comments call per open PR with a local worktree, each under the comment budget; a call
	// that fails or runs out of budget marks the card unread, so it keeps the cached review fields (#611).
	branches := worktreeBranches(ctx, root)
	commentTimeout := ghCommentBudget(ctx)
	var wg sync.WaitGroup
	slots := make(chan struct{}, giteaCommentFetchLimit)
	for i := range openPRs {
		pr := &openPRs[i]
		if !branches[pr.HeadRef] {
			continue
		}
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			out, err := ghList(ctx, commentTimeout, "pr", "view", strconv.Itoa(pr.Number), "--json", "comments")
			if err != nil {
				pr.CommentsUnread = true
				return
			}
			var view struct {
				Comments []forgeComment `json:"comments"`
			}
			if json.Unmarshal(out, &view) != nil {
				pr.CommentsUnread = true
				return
			}
			pr.setPRComments(view.Comments)
		})
	}
	wg.Wait()
	for _, it := range mergeOpenClosed(openIssues, closedIssues) {
		cards = append(cards, mapForgeItemToCard(it, false, "github"))
	}
	prPayloads := func(prs []ghPR) []forgeIssuePayload {
		out := make([]forgeIssuePayload, 0, len(prs))
		for _, pr := range prs {
			pr.Draft = pr.IsDraft
			out = append(out, pr.forgeIssuePayload)
		}
		return out
	}
	for _, pr := range mergeOpenClosed(prPayloads(openPRs), prPayloads(closedPRs)) {
		cards = append(cards, mapForgeItemToCard(pr, true, "github"))
	}
	return cards, nil
}

func mapForgeItemToCard(it forgeIssuePayload, isPR bool, forgeName string) BoardCard {
	var labels []string
	for _, l := range it.Labels {
		if l.Name != "" {
			labels = append(labels, l.Name)
		}
	}
	branch := it.HeadRef
	if branch == "" && it.Head != nil {
		branch = it.Head.Ref
	}
	headSHA := strings.TrimSpace(it.HeadRefOid)
	if headSHA == "" && it.Head != nil {
		headSHA = strings.TrimSpace(it.Head.SHA)
	}
	draft := it.Draft || (it.PullRequest != nil && it.PullRequest.Draft)
	merged := isPR && (it.Merged || (it.PullRequest != nil && it.PullRequest.Merged) || strings.EqualFold(it.State, "merged") || strings.TrimSpace(it.MergedAt) != "" || strings.TrimSpace(it.GiteaMergedAt) != "")
	cardType := "issue"
	if isPR {
		cardType = "pr"
	}
	// type:epic marks an issue; a PR stays a pr card, so next and queue-check still read its claims (#623 D1).
	if !isPR && slices.Contains(labels, "type:epic") {
		cardType = "epic"
	}
	col := classifyCardColumn(strings.ToLower(it.State), isPR, draft, labels)
	ms, msDesc := "", ""
	if it.Milestone != nil {
		ms, msDesc = it.Milestone.Title, it.Milestone.Description
	}
	u := it.HTMLURL
	if u == "" {
		u = it.URL
	}
	var dependsOn, claims []int
	var dependsElsewhere bool
	rulings := it.Rulings
	open := strings.EqualFold(it.State, "open")
	if open && isPR {
		claims = parseClaims(it.Body, u)
	} else if open {
		bodies, _ := parseIssueComments(it.Comments)
		dependsOn, dependsElsewhere = parseDependsOn(append(append([]string{it.Body}, bodies...), it.CommentBodies...)...)
		rulings = judgeRulings(append(issueCommentList(it.Comments), it.IssueComments...))
	}
	prefix := "GH"
	if forgeName == "gitea" {
		prefix = "GT"
	}
	if isPR {
		prefix += "-PR"
	}
	return BoardCard{
		ID:        fmt.Sprintf("%s-%d", prefix, it.Number),
		Number:    it.Number,
		Title:     it.Title,
		Column:    col,
		Type:      cardType,
		Merged:    merged,
		HeadSHA:   headSHA,
		Labels:    labels,
		Agent:     inferAgentFromBranch(branch),
		Branch:    branch,
		Milestone: ms,
		Decision:  extractDecisionSummary(it, labels, ms),
		// shortcut: every card copies its milestone's description, keep one per milestone if open issues reach the hundreds.
		MilestoneDescription: msDesc,
		DependsOn:            dependsOn,
		DependsOnElsewhere:   dependsElsewhere,
		Claims:               claims,
		CommentsUnread:       open && it.CommentsUnread,
		Review:               it.Review,
		Rejections:           it.Rejections,
		RoundsContinue:       it.RoundsContinue,
		GateApprovedSHA:      it.GateApprovedSHA,
		Rulings:              rulings,
		ReviewURL:            it.ReviewURL,
		HandoffURL:           it.HandoffURL,
		Forge:                forgeName,
		URL:                  u,
		UpdatedAt:            time.Now().UTC(),
	}
}

// extractDecisionSummary returns an issue's recorded decision: the first decision line of its newest comment that has
// one, else of its body, else a decision: label, skipping placement-only records for milestone, else the newest
// placement-only record. A placement line that also rules is a ruling and is stored whole, like every decision; only
// display transforms it (#678, amended D3).
func extractDecisionSummary(it forgeIssuePayload, labels []string, milestone string) string {
	bodies, _ := parseIssueComments(it.Comments)
	bodies = append(bodies, it.CommentBodies...)
	sources := make([]string, 0, len(bodies)+1)
	for i := len(bodies) - 1; i >= 0; i-- {
		sources = append(sources, bodies[i])
	}
	sources = append(sources, it.Body)
	// Every decision is stored whole: a cut can drop or create the colon, verb or milestone token Q3 re-reads, and a
	// ruling's text taken alone can read as a standalone placement, so Q3 classifies exactly the line extraction did
	// (#678 review rounds 1 to 4). displayDecision transforms it for display only.
	placement := ""
	for _, text := range sources {
		for _, line := range decisionLines(text) {
			isPlacement, marker := placementRecord(line, milestone)
			switch {
			case !isPlacement:
				return line
			case marker >= 0:
				return line
			case placement == "":
				placement = line
			}
		}
	}
	for _, l := range labels {
		if strings.HasPrefix(strings.ToLower(l), "decision:") {
			return l
		}
	}
	return placement
}

// decisionDateRe marks an "Owner decision"/"Owner ruling" line as a ruling: the dateless form is how an owner question
// reads ("Owner decision needed: ..."), and Q3 must not report an issue still waiting on the owner as decided (#421).
var decisionDateRe = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)

// decisionLines returns every decision line of text, trimmed and uncut, so a placement is classified before the cut
// can drop a ruling marker (#678).
func decisionLines(text string) []string {
	var out []string
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		lower := strings.ToLower(strings.TrimLeft(line, "*_"))
		owner := strings.HasPrefix(lower, "owner decision") || strings.HasPrefix(lower, "owner ruling")
		if strings.HasPrefix(lower, "decision:") || strings.HasPrefix(lower, "ruling:") || (owner && decisionDateRe.MatchString(line)) {
			out = append(out, line)
		}
	}
	return out
}

// displayDecision is how the session summary and the Q3 message show a recorded decision: a placement line carrying a
// ruling is shown from its marker, then every decision is cut to 120 characters. Display only; the stored decision and
// its classification are unchanged (#678 amended D3).
func displayDecision(decision, milestone string) string {
	if isPlacement, marker := placementRecord(decision, milestone); isPlacement && marker >= 0 {
		decision = decision[marker:]
	}
	return cutDecision(decision)
}

func cutDecision(line string) string {
	if len(line) > 120 {
		return line[:120]
	}
	return line
}

// rulingMarkerRe finds an explicit ruling on a placement line, such as "placed in v0.4.17 Cleanup. Ruling: keep the cap."
var rulingMarkerRe = regexp.MustCompile(`(?i)\b(decision|ruling):`)

// placementRecord reports whether line is a note placing the issue in milestone (#678): its text after the first colon
// starts with a placement verb and the line names the milestone title's first word. A Decision: or Ruling: marker after that colon makes it a ruling too; marker is
// its offset in line, else -1. A placement record that is not a ruling does not resolve Q3, though it stays the
// recorded decision when an issue has nothing else.
func placementRecord(line, milestone string) (isPlacement bool, marker int) {
	colon := strings.Index(line, ":")
	words := strings.Fields(milestone)
	if colon < 0 || len(words) == 0 {
		return false, -1
	}
	rest := line[colon+1:]
	lead := strings.ToLower(strings.TrimLeft(rest, " \t*_"))
	verb := false
	for _, p := range []string{"placed in ", "placed on ", "placed at ", "scheduled in "} {
		verb = verb || strings.HasPrefix(lead, p)
	}
	if !verb || !hasWord(rest, words[0]) {
		return false, -1
	}
	if loc := rulingMarkerRe.FindStringIndex(rest); loc != nil {
		return true, colon + 1 + loc[0]
	}
	return true, -1
}

// placementOnly reports whether a recorded decision is a placement record that does not rule, which Q3 skips (#678).
func placementOnly(decision, milestone string) bool {
	isPlacement, marker := placementRecord(decision, milestone)
	return isPlacement && marker < 0
}

// hasWord reports whether word appears in line as a whole token, ignoring case; a token keeps its inner dots and
// hyphens, so "v0.4.17." holds v0.4.17 and "v0.4.170" does not, and "v0.1.0-alpha.19" holds a pre-release title
// whole and not v0.1.0-alpha.1 (#779). A word that is only dots and hyphens, such as "-", matches only an identical
// token, so a stray "." never stands in for it.
func hasWord(line, word string) bool {
	tokens := strings.FieldsFunc(line, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '-'
	})
	want := strings.Trim(word, ".-")
	for _, t := range tokens {
		if want == "" {
			if t == word {
				return true
			}
			continue
		}
		if strings.EqualFold(strings.Trim(t, ".-"), want) {
			return true
		}
	}
	return false
}

func classifyCardColumn(stateStr string, isPR, draft bool, labels []string) string {
	if stateStr == "closed" || stateStr == "merged" {
		return "done"
	}
	for _, l := range labels {
		switch strings.ToLower(l) {
		case "status:needs-decision":
			return "needs-decision"
		case "status:blocked":
			return "blocked"
		}
	}
	if isPR {
		if draft {
			return "in-progress"
		}
		return "in-review"
	}
	return "backlog"
}

// HandoffPost is what posting a handoff comment learned about the branch's open PR; the PR fields feed its commit
// statuses (#302) and are empty when the forge did not say.
type HandoffPost struct {
	Posted     bool
	Existing   bool // the PR's newest handoff comment already had this body, so nothing was sent (#320)
	Number     int
	HeadSHA    string
	PRURL      string
	CommentURL string
}

// ErrPostUncertain marks a handoff comment send that timed out: the forge may hold the comment or not (#320).
var ErrPostUncertain = errors.New("outcome unknown")

// HandoffCommentReadTimeout bounds the pre-post comment read, apart from the post's own budget (#320). A test
// seam: a dedupe test widens it so a fake gh slowed by a loaded machine is not read as a failed read (#364).
var HandoffCommentReadTimeout = 2 * time.Second

// handoffPostTimeout bounds the handoff comment post. A variable so a test can time a send out quickly (#320).
var handoffPostTimeout = 5 * time.Second

func isTimeout(err error) bool {
	var ne net.Error
	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
}

// newestHandoffMatches returns the newest five-field handoff comment when its body equals body. Only the newest
// counts, so a deliberate A, B, A sequence posts the second A (#320).
func newestHandoffMatches(comments []forgeComment, body string) (forgeComment, bool) {
	norm := func(s string) string { return strings.ReplaceAll(strings.TrimSpace(s), "\r\n", "\n") }
	for i := len(comments) - 1; i >= 0; i-- {
		if isHandoffComment(comments[i].Body) {
			return comments[i], norm(comments[i].Body) == norm(body)
		}
	}
	return forgeComment{}, false
}

// ghNewestHandoffMatches reads PR number's comments under HandoffCommentReadTimeout; a failed read matches nothing.
func ghNewestHandoffMatches(ctx context.Context, root string, repoArgs []string, number int, body string) (forgeComment, bool) {
	rctx, cancel := context.WithTimeout(ctx, HandoffCommentReadTimeout)
	defer cancel()
	read := ghCommand(rctx, ReadToken(), append([]string{"pr", "view", strconv.Itoa(number), "--json", "comments"}, repoArgs...)...)
	read.Dir = root
	out, err := read.Output()
	var view struct {
		Comments []forgeComment `json:"comments"`
	}
	if err != nil || json.Unmarshal(out, &view) != nil {
		return forgeComment{}, false
	}
	return newestHandoffMatches(view.Comments, body)
}

// PostPRHandoffComment posts the 5-field handoff block to the open PR for branch on GitHub or Gitea; a branch with
// no open PR returns the zero HandoffPost and no error (#445). When the
// PR's newest handoff comment already has this body it sends nothing and sets Existing; a failed comment read
// posts anyway. A send that times out returns an error wrapping ErrPostUncertain (#320).
func PostPRHandoffComment(ctx context.Context, root string, cfg ForgeConfig, branch, body string) (HandoffPost, error) {
	var post HandoffPost
	branch = strings.TrimSpace(branch)
	body = strings.TrimSpace(body)
	if branch == "" || body == "" {
		return post, nil
	}
	switch cfg.Provider {
	case ForgeGitHub:
		if _, err := exec.LookPath("gh"); err != nil {
			return post, fmt.Errorf("gh CLI not found")
		}
		// The comment goes to the configured repository, as sync reads it, not the checkout's remote (#623 D4).
		repoArgs, err := ghRepoArgs(cfg)
		if err != nil {
			return post, err
		}
		return ghPostPRHandoffComment(ctx, root, repoArgs, branch, body)

	case ForgeGitea:
		cfg, err := giteaTarget(cfg)
		if err != nil {
			return post, err
		}
		client := &http.Client{Timeout: handoffPostTimeout}
		token := giteaToken(WriteToken())
		pullsURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/pulls?state=open", strings.TrimRight(cfg.BaseURL, "/"), cfg.Owner, cfg.Repo)
		prs, err := fetchGiteaPages(ctx, client, token, pullsURL)
		if err != nil {
			return post, fmt.Errorf("gitea pulls: %w", err)
		}
		for _, pr := range prs {
			ref := pr.HeadRef
			if ref == "" && pr.Head != nil {
				ref = pr.Head.Ref
			}
			if ref == branch {
				post.Number, post.PRURL = pr.Number, pr.HTMLURL
				if pr.Head != nil {
					post.HeadSHA = pr.Head.SHA
				}
				break
			}
		}
		if post.Number == 0 {
			return HandoffPost{}, nil
		}
		commentURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/issues/%d/comments", strings.TrimRight(cfg.BaseURL, "/"), cfg.Owner, cfg.Repo, post.Number)
		// fetchGiteaIssueComments returns nil on any failure, which posts as before.
		if c, ok := newestHandoffMatches(fetchGiteaIssueComments(ctx, client, giteaToken(ReadToken()), commentURL), body); ok {
			post.Posted, post.Existing, post.CommentURL = true, true, c.link()
			return post, nil
		}
		payload, _ := json.Marshal(map[string]string{"body": body})
		postReq, err := http.NewRequestWithContext(ctx, http.MethodPost, commentURL, bytes.NewReader(payload))
		if err != nil {
			return HandoffPost{}, err
		}
		postReq.Header.Set("Content-Type", "application/json")
		if token != "" {
			postReq.Header.Set("Authorization", "token "+token)
		}
		// A context already done here sends nothing, so its error is not a timed-out send.
		if err := ctx.Err(); err != nil {
			return HandoffPost{}, fmt.Errorf("gitea post comment not sent: %w", err)
		}
		postResp, err := client.Do(postReq)
		if err != nil {
			if isTimeout(err) {
				return HandoffPost{}, fmt.Errorf("gitea post comment: %v: %w", err, ErrPostUncertain)
			}
			return HandoffPost{}, err
		}
		defer postResp.Body.Close()
		if postResp.StatusCode >= 300 {
			return HandoffPost{}, fmt.Errorf("gitea post comment returned %d", postResp.StatusCode)
		}
		post.Posted = true
		var created forgeComment
		if raw, err := io.ReadAll(io.LimitReader(postResp.Body, 1<<20)); err == nil && json.Unmarshal(raw, &created) == nil {
			post.CommentURL = created.link()
		}
		return post, nil

	default:
		return post, nil
	}
}

// ghPostPRHandoffComment is PostPRHandoffComment on GitHub. gh pr comment <branch> also finds a merged or closed
// PR, so the open PR is listed first; none posts nothing, as on Gitea (#445).
func ghPostPRHandoffComment(ctx context.Context, root string, repoArgs []string, branch, body string) (HandoffPost, error) {
	var post HandoffPost
	// The CLI passes a context with no deadline, so the lookup carries the read budget itself; a stalled list is a
	// read that failed, and nothing has been sent (#483 review).
	lctx, cancel := context.WithTimeout(ctx, HandoffCommentReadTimeout)
	list := ghCommand(lctx, ReadToken(), append([]string{"pr", "list", "--head", branch, "--state", "open", "--json", "number,headRefOid,url", "--limit", "1"}, repoArgs...)...)
	list.Dir = root
	var stderr bytes.Buffer
	list.Stderr = &stderr
	out, err := list.Output()
	if lctx.Err() != nil {
		err = fmt.Errorf("%w (%w)", err, lctx.Err())
	}
	cancel()
	if err != nil {
		return post, fmt.Errorf("gh pr list --head %s: %w (%s)", branch, err, strings.TrimSpace(stderr.String()))
	}
	var prs []struct {
		Number     int    `json:"number"`
		HeadRefOid string `json:"headRefOid"`
		URL        string `json:"url"`
	}
	if err := json.Unmarshal(out, &prs); err != nil {
		return post, fmt.Errorf("gh pr list --head %s: %w", branch, err)
	}
	if len(prs) == 0 || prs[0].Number <= 0 {
		return post, nil
	}
	post.Number, post.HeadSHA, post.PRURL = prs[0].Number, prs[0].HeadRefOid, prs[0].URL
	if c, ok := ghNewestHandoffMatches(ctx, root, repoArgs, post.Number, body); ok {
		post.Posted, post.Existing, post.CommentURL = true, true, c.link()
		return post, nil
	}
	cctx, cancel := context.WithTimeout(ctx, handoffPostTimeout)
	defer cancel()
	cmd := ghCommand(cctx, WriteToken(), append([]string{"pr", "comment", strconv.Itoa(post.Number), "--body", body}, repoArgs...)...)
	cmd.Dir = root
	stderr.Reset()
	cmd.Stderr = &stderr
	out, err = cmd.Output()
	if err != nil {
		// A deadline that stopped gh from starting sent nothing; only a started send is uncertain.
		if cmd.Process != nil && errors.Is(cctx.Err(), context.DeadlineExceeded) {
			return post, fmt.Errorf("gh pr comment %d timed out: %w", post.Number, ErrPostUncertain)
		}
		return post, fmt.Errorf("gh pr comment %d: %w (%s)", post.Number, err, strings.TrimSpace(stderr.String()))
	}
	post.Posted = true
	// gh pr comment prints the new comment's URL on stdout.
	if lines := strings.Fields(string(out)); len(lines) > 0 && strings.HasPrefix(lines[len(lines)-1], "https://") {
		post.CommentURL = lines[len(lines)-1]
	}
	return post, nil
}

// BootstrapForgeLabels seeds the 4 standard workflow labels on GitHub or Gitea.
func BootstrapForgeLabels(ctx context.Context, root string, cfg ForgeConfig) ([]string, error) {
	var created []string
	switch cfg.Provider {
	case ForgeGitea:
		cfg, err := giteaTarget(cfg)
		if err != nil {
			return nil, err
		}
		client := &http.Client{Timeout: 5 * time.Second}
		token := giteaToken(WriteToken())
		endpoint := fmt.Sprintf("%s/api/v1/repos/%s/%s/labels", strings.TrimRight(cfg.BaseURL, "/"), cfg.Owner, cfg.Repo)
		for _, lbl := range StandardLabels {
			payload, _ := json.Marshal(map[string]string{
				"name":        lbl.Name,
				"color":       "#" + lbl.Color,
				"description": lbl.Description,
			})
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
			if err != nil {
				return created, err
			}
			req.Header.Set("Content-Type", "application/json")
			if token != "" {
				req.Header.Set("Authorization", "token "+token)
			}
			resp, err := client.Do(req)
			if err != nil {
				return created, err
			}
			resp.Body.Close()
			if resp.StatusCode >= 300 && resp.StatusCode != http.StatusConflict && resp.StatusCode != http.StatusUnprocessableEntity {
				return created, fmt.Errorf("gitea create label %s returned %d", lbl.Name, resp.StatusCode)
			}
			created = append(created, lbl.Name)
		}
		return created, nil

	case ForgeGitHub:
		for _, lbl := range StandardLabels {
			cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			cmd := ghCommand(cctx, WriteToken(), "label", "create", lbl.Name, "--color", lbl.Color, "--description", lbl.Description, "--force")
			cmd.Dir = root
			err := cmd.Run()
			cancel()
			if err != nil {
				return created, fmt.Errorf("gh label create %s: %w", lbl.Name, err)
			}
			created = append(created, lbl.Name)
		}
		return created, nil

	default:
		return nil, fmt.Errorf("no remote forge configured (provider=%s)", cfg.Provider)
	}
}
