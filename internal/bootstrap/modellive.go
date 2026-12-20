package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/c360studio/ateam/internal/review"
)

// ModelEndpoints are the provider model-list API roots; tests point them at httptest servers.
type ModelEndpoints struct {
	Anthropic, OpenAI, Gemini string
}

// DefaultModelEndpoints are the public provider APIs.
var DefaultModelEndpoints = ModelEndpoints{
	Anthropic: "https://api.anthropic.com",
	OpenAI:    "https://api.openai.com",
	Gemini:    "https://generativelanguage.googleapis.com",
}

const (
	modelsCachePath = ".ateam/models.json"
	modelsCacheTTL  = 24 * time.Hour
	maxModelPages   = 20
)

type modelsCache struct {
	Providers map[string]cachedModels `json:"providers"`
}

type cachedModels struct {
	FetchedAt time.Time `json:"fetched_at"`
	Endpoint  string    `json:"endpoint"`
	IDs       []string  `json:"ids"`
}

var modelProviders = []string{"claude", "codex", "gemini"}

// providerKey returns the API key the environment holds for an ateam provider, or "".
func providerKey(provider string) string {
	names := map[string][]string{"claude": {"ANTHROPIC_API_KEY"}, "codex": {"OPENAI_API_KEY"}, "gemini": {"GEMINI_API_KEY", "GOOGLE_API_KEY"}}[provider]
	for _, n := range names {
		if v := strings.TrimSpace(os.Getenv(n)); v != "" {
			return v
		}
	}
	return ""
}

// CheckProviderModels compares each provider's served model IDs with model_tiers (#505 D4). A cache entry younger
// than 24 hours is used without a request; a provider without a key and without a fresh entry is "not checked".
// Only IDs are cached, never a key.
func CheckProviderModels(ctx context.Context, root string, client *http.Client, ep ModelEndpoints, now time.Time) (status map[string]string, warnings []string) {
	status = map[string]string{}
	tiers, ok := readPolicyTiers(root)
	if !ok {
		for _, p := range modelProviders {
			status[p] = "not checked: no parsable " + reviewPolicyPath
		}
		return status, nil
	}
	cachePath := filepath.Join(root, modelsCachePath)
	var cache modelsCache
	_ = readJSON(cachePath, &cache)
	if cache.Providers == nil {
		cache.Providers = map[string]cachedModels{}
	}
	dirty := false
	for _, p := range modelProviders {
		entry, hit := cache.Providers[p]
		if hit && now.Sub(entry.FetchedAt) >= 0 && now.Sub(entry.FetchedAt) < modelsCacheTTL {
			status[p] = fmt.Sprintf("cached %s (%d models)", entry.FetchedAt.UTC().Format(time.RFC3339), len(entry.IDs))
		} else {
			key := providerKey(p)
			if key == "" {
				status[p] = "not checked: no key"
				continue
			}
			ids, endpoint, err := fetchModelIDs(ctx, client, ep, p, key)
			if err != nil {
				status[p] = "not checked: " + err.Error()
				continue
			}
			entry = cachedModels{FetchedAt: now, Endpoint: endpoint, IDs: ids}
			cache.Providers[p] = entry
			dirty = true
			status[p] = fmt.Sprintf("fetched (%d models)", len(ids))
		}
		warnings = append(warnings, servedModelWarnings(p, entry, tiers)...)
	}
	if dirty {
		if err := writeModelsCache(cachePath, cache); err != nil {
			warnings = append(warnings, modelsCachePath+": "+err.Error())
		}
	}
	return status, warnings
}

func writeModelsCache(path string, cache modelsCache) error {
	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// fetchModelIDs pages through one provider's model list.
func fetchModelIDs(ctx context.Context, client *http.Client, ep ModelEndpoints, provider, key string) ([]string, string, error) {
	var ids []string
	var endpoint string
	cursor := ""
	for page := 0; page < maxModelPages; page++ {
		var req *http.Request
		var err error
		switch provider {
		case "claude":
			endpoint = strings.TrimRight(ep.Anthropic, "/") + "/v1/models"
			q := "?limit=1000"
			if cursor != "" {
				q += "&after_id=" + url.QueryEscape(cursor)
			}
			req, err = http.NewRequestWithContext(ctx, http.MethodGet, endpoint+q, nil)
			if err == nil {
				req.Header.Set("x-api-key", key)
				req.Header.Set("anthropic-version", "2023-06-01")
			}
		case "codex":
			endpoint = strings.TrimRight(ep.OpenAI, "/") + "/v1/models"
			req, err = http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
			if err == nil {
				req.Header.Set("Authorization", "Bearer "+key)
			}
		default:
			endpoint = strings.TrimRight(ep.Gemini, "/") + "/v1beta/models"
			q := "?pageSize=1000"
			if cursor != "" {
				q += "&pageToken=" + url.QueryEscape(cursor)
			}
			req, err = http.NewRequestWithContext(ctx, http.MethodGet, endpoint+q, nil)
			if err == nil {
				req.Header.Set("x-goog-api-key", key)
			}
		}
		if err != nil {
			return nil, endpoint, err
		}
		var body struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
			HasMore bool   `json:"has_more"`
			LastID  string `json:"last_id"`
			Models  []struct {
				Name string `json:"name"`
			} `json:"models"`
			NextPageToken string `json:"nextPageToken"`
		}
		if err := getJSON(client, req, &body); err != nil {
			// The error names the endpoint and status only; the key travels in a header and is never formatted.
			return nil, endpoint, fmt.Errorf("%s: %w", endpoint, err)
		}
		for _, d := range body.Data {
			ids = append(ids, d.ID)
		}
		for _, m := range body.Models {
			ids = append(ids, strings.TrimPrefix(m.Name, "models/"))
		}
		switch {
		case provider == "claude" && body.HasMore && body.LastID != "":
			cursor = body.LastID
		case provider == "gemini" && body.NextPageToken != "":
			cursor = body.NextPageToken
		default:
			slices.Sort(ids)
			return slices.Compact(ids), endpoint, nil
		}
	}
	return nil, endpoint, fmt.Errorf("%s: more than %d pages", endpoint, maxModelPages)
}

func getJSON(client *http.Client, req *http.Request, v any) error {
	resp, err := client.Do(req)
	if err != nil {
		return err // the URL it quotes carries no key: keys travel in headers
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(v)
}

var versionToken = regexp.MustCompile(`^\d+(\.\d+)*$`)
var dateToken = regexp.MustCompile(`^\d{8}$`)

// modelFamily splits a model ID into its family stem (the word segments) and version (the numeric segments, with
// an eight-digit date dropped): gpt-6.2-astra is family gpt-astra at version 6.2.
func modelFamily(id string) (stem string, version []int) {
	var words []string
	for _, tok := range strings.Split(looseEntry(id), "-") {
		switch {
		case dateToken.MatchString(tok):
		case versionToken.MatchString(tok):
			for _, part := range strings.Split(tok, ".") {
				n, _ := strconv.Atoi(part)
				version = append(version, n)
			}
		case tok != "":
			words = append(words, tok)
		}
	}
	return strings.Join(words, "-"), version
}

// servedModelWarnings warns on served IDs newer than every listed member of their family, and on listed
// versioned IDs the provider no longer serves. A one-word family (gpt) is too broad to pair and is skipped.
func servedModelWarnings(provider string, served cachedModels, tiers review.ModelTiers) []string {
	idx := tierIndex(tiers)
	prefix := provider + ":"
	newest := map[string][]int{}
	newestID := map[string]string{}
	var listed []string
	for entry := range idx {
		model, ok := strings.CutPrefix(entry, prefix)
		if !ok {
			continue
		}
		listed = append(listed, model)
		stem, v := modelFamily(model)
		if len(v) == 0 || !strings.Contains(stem, "-") {
			continue
		}
		if cur, ok := newest[stem]; !ok || slices.Compare(v, cur) > 0 {
			newest[stem], newestID[stem] = v, model
		}
	}
	slices.Sort(listed)
	servedSet := map[string]bool{}
	var warnings []string
	for _, id := range served.IDs {
		servedSet[looseEntry(id)] = true
		if _, ok := idx[prefix+looseEntry(id)]; ok {
			continue
		}
		stem, v := modelFamily(id)
		if cur, ok := newest[stem]; ok && len(v) > 0 && slices.Compare(v, cur) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s: %s serves %s, newer than %s%s, and model_tiers does not list it", reviewPolicyPath, served.Endpoint, id, prefix, newestID[stem]))
		}
	}
	for _, model := range listed {
		if strings.ContainsAny(model, "0123456789") && !servedSet[model] {
			warnings = append(warnings, fmt.Sprintf("%s: model_tiers lists %s%s, which %s does not serve (retired, or offered only through a subscription client)", reviewPolicyPath, prefix, model, served.Endpoint))
		}
	}
	return warnings
}

// ForgeTarget names the repository whose merged pull requests CheckRecentPRModels reads.
type ForgeTarget struct {
	Provider, BaseURL, Owner, Repo, Token string
}

const recentPRCount = 20

// CheckRecentPRModels warns on each implemented-by: or reviewed-by: model on the last 20 merged pull requests that
// model_tiers cannot rank (#505 D5): a model already in use shows up even when no configuration names it.
func CheckRecentPRModels(ctx context.Context, root string, client *http.Client, f ForgeTarget) (string, []string) {
	tiers, ok := readPolicyTiers(root)
	if !ok {
		return "not checked: no parsable " + reviewPolicyPath, nil
	}
	api, err := forgeAPIRoot(f)
	if err != nil {
		return "not checked: " + err.Error(), nil
	}
	merged, capped, err := listMergedPRs(ctx, client, f, api)
	if err != nil {
		return "not checked: " + err.Error(), nil
	}
	idx := tierIndex(tiers)
	seen := map[string]bool{}
	var warnings []string
	for _, pr := range merged {
		for _, r := range prRuns(pr.Body) {
			key := r.Provider + ":" + looseEntry(r.Model)
			if _, ok := idx[key]; ok || seen[key] {
				continue
			}
			seen[key] = true
			warnings = append(warnings, fmt.Sprintf("PR #%d names %s:%s, which %s model_tiers does not rank; the merge gate treats it as unranked", pr.Number, r.Provider, r.Model, reviewPolicyPath))
		}
	}
	status := fmt.Sprintf("read %d merged pull requests", len(merged))
	if capped {
		status += fmt.Sprintf(" (incomplete: stopped after %d pages of closed pull requests)", maxPRPages)
	}
	return status, warnings
}

const maxPRPages = 5

type mergedPR struct {
	Number    int     `json:"number"`
	Body      string  `json:"body"`
	MergedAt  *string `json:"merged_at"`
	UpdatedAt string  `json:"updated_at"`
	merged    time.Time
}

// listMergedPRs returns the recentPRCount most recently merged pull requests, newest first. Neither forge lists
// merged pull requests on their own, so it pages through closed ones, newest update first. Holding recentPRCount
// merges is not enough to stop: an old merge updated today (a comment) sorts ahead of a merge from this morning.
// A pull request's update time is never earlier than its merge time, so once the last pull request read was updated
// before the oldest merge kept, no unread one can have merged later, and the scan stops. A short page also ends it;
// reaching maxPRPages without either proof sets capped.
func listMergedPRs(ctx context.Context, client *http.Client, f ForgeTarget, api string) (merged []mergedPR, capped bool, err error) {
	perPage := 100
	if f.Provider == "gitea" {
		perPage = 50
	}
	for page := 1; ; page++ {
		if page > maxPRPages {
			capped = true
			break
		}
		q := fmt.Sprintf("/pulls?state=closed&sort=updated&direction=desc&per_page=%d&page=%d", perPage, page)
		if f.Provider == "gitea" {
			q = fmt.Sprintf("/pulls?state=closed&sort=recentupdate&limit=%d&page=%d", perPage, page)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+q, nil)
		if err != nil {
			return nil, false, err
		}
		req.Header.Set("Accept", "application/json")
		if f.Token != "" {
			req.Header.Set("Authorization", "token "+f.Token)
		}
		var pulls []mergedPR
		if err := getJSON(client, req, &pulls); err != nil {
			return nil, false, err
		}
		var lastUpdated time.Time
		for _, pr := range pulls {
			// Gitea may answer with a zone offset, so times are parsed rather than compared as text.
			if u, err := time.Parse(time.RFC3339, pr.UpdatedAt); err == nil {
				lastUpdated = u
			} else {
				lastUpdated = time.Time{} // unknown: no proof from this page
			}
			if pr.MergedAt == nil || *pr.MergedAt == "" {
				continue
			}
			m, err := time.Parse(time.RFC3339, *pr.MergedAt)
			if err != nil {
				continue
			}
			pr.merged = m
			merged = append(merged, pr)
		}
		slices.SortStableFunc(merged, func(a, b mergedPR) int { return b.merged.Compare(a.merged) })
		if len(merged) > recentPRCount {
			merged = merged[:recentPRCount]
		}
		if len(pulls) < perPage {
			break
		}
		if len(merged) == recentPRCount && !lastUpdated.IsZero() && lastUpdated.Before(merged[recentPRCount-1].merged) {
			break
		}
	}
	return merged, capped, nil
}

// prRuns reads the runs on a description's implemented-by: and reviewed-by: lines with the merge gate's parser.
// A reviewed-by: line has the same grammar, so it is parsed by renaming its prefix.
func prRuns(body string) []review.Run {
	var runs []review.Run
	for _, l := range strings.Split(body, "\n") {
		l = strings.TrimSuffix(l, "\r")
		if rest, ok := strings.CutPrefix(l, "reviewed-by:"); ok {
			l = "implemented-by:" + rest
		} else if !strings.HasPrefix(l, "implemented-by:") {
			continue
		}
		if r, err := review.Implementers(l); err == nil {
			runs = append(runs, r...)
		}
	}
	return runs
}

// forgeAPIRoot builds the repository API root. The token is sent only over HTTPS, or to a literal loopback address
// for test fixtures, so a remote rewritten to plain http cannot leak it.
func forgeAPIRoot(f ForgeTarget) (string, error) {
	if f.Provider != "github" && f.Provider != "gitea" {
		return "", fmt.Errorf("no GitHub or Gitea origin")
	}
	if err := review.UnnamedRepository(f.Owner, f.Repo); err != nil {
		return "", err
	}
	for _, s := range []string{f.Owner, f.Repo} {
		if !forgeSegmentRe.MatchString(s) || s == "." || s == ".." {
			return "", fmt.Errorf("invalid forge owner or repository")
		}
	}
	base, err := url.Parse(f.BaseURL)
	if err != nil || base.Host == "" || base.User != nil {
		return "", fmt.Errorf("invalid forge base URL")
	}
	ip := net.ParseIP(base.Hostname())
	if base.Scheme != "https" && !(base.Scheme == "http" && ip != nil && ip.IsLoopback()) {
		return "", fmt.Errorf("forge base URL is not HTTPS")
	}
	root := strings.TrimRight(base.String(), "/")
	if f.Provider == "gitea" {
		if err := review.CheckGiteaAddress(f.BaseURL); err != nil {
			return "", err
		}
		root += "/api/v1"
	}
	return root + "/repos/" + f.Owner + "/" + f.Repo, nil
}

var forgeSegmentRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
