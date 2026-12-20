package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// tiersPolicy writes a policy that review.ParsePolicy accepts, with the given tiers.
func tiersPolicy(t *testing.T, root string, frontier, workhorse, light []string) {
	t.Helper()
	p := map[string]any{
		"version":     1,
		"model_tiers": map[string][]string{"frontier": frontier, "workhorse": workhorse, "light": light},
		"effort_bands": map[string]map[string][]string{
			"claude": {"high": {"high"}}, "codex": {"high": {"high"}}, "gemini": {"high": {"high"}},
		},
		"cross_provider": true,
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, root, map[string]string{reviewPolicyPath: string(data)})
}

func joined(ws []string) string { return strings.Join(ws, "\n") }

// spec: model-review / Doctor checks the model table
func TestReferenceTiersMatchPolicy(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", reviewPolicyPath))
	if err != nil {
		t.Fatal(err)
	}
	var own, ref struct {
		ModelTiers json.RawMessage `json:"model_tiers"`
	}
	if err := json.Unmarshal(data, &own); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(referenceTiers, &ref); err != nil {
		t.Fatal(err)
	}
	var a, b any
	_ = json.Unmarshal(own.ModelTiers, &a)
	_ = json.Unmarshal(ref.ModelTiers, &b)
	aj, _ := json.Marshal(a)
	bj, _ := json.Marshal(b)
	if string(aj) != string(bj) {
		t.Fatalf("internal/bootstrap/reference-tiers.json differs from %s model_tiers; copy it over", reviewPolicyPath)
	}
}

// spec: model-review / Doctor checks the model table
func TestCheckReferenceTiers(t *testing.T) {
	var ref struct {
		ModelTiers struct{ Frontier, Workhorse, Light []string } `json:"model_tiers"`
	}
	if err := json.Unmarshal(referenceTiers, &ref); err != nil {
		t.Fatal(err)
	}
	t.Run("agrees", func(t *testing.T) {
		root := t.TempDir()
		tiersPolicy(t, root, ref.ModelTiers.Frontier, ref.ModelTiers.Workhorse, ref.ModelTiers.Light)
		if w := CheckReferenceTiers(root); len(w) != 0 {
			t.Fatalf("want no warnings, got %q", w)
		}
	})
	// Entry order within a tier is reviewer preference (#704), so reordering must not warn.
	t.Run("reordered", func(t *testing.T) {
		root := t.TempDir()
		rev := func(s []string) []string { r := slices.Clone(s); slices.Reverse(r); return r }
		tiersPolicy(t, root, rev(ref.ModelTiers.Frontier), rev(ref.ModelTiers.Workhorse), rev(ref.ModelTiers.Light))
		if w := CheckReferenceTiers(root); len(w) != 0 {
			t.Fatalf("want no warnings for a reordered tier, got %q", w)
		}
	})
	t.Run("sol in frontier and luna missing", func(t *testing.T) {
		root := t.TempDir()
		var workhorse, light []string
		for _, e := range ref.ModelTiers.Workhorse {
			if e != "codex:gpt-6-sol" {
				workhorse = append(workhorse, e)
			}
		}
		for _, e := range ref.ModelTiers.Light {
			if e != "codex:gpt-6-luna" {
				light = append(light, e)
			}
		}
		tiersPolicy(t, root, append([]string{"codex:GPT-6 Sol"}, ref.ModelTiers.Frontier...), workhorse, light)
		before, _ := os.ReadFile(filepath.Join(root, reviewPolicyPath))
		got := joined(CheckReferenceTiers(root))
		for _, want := range []string{"ranks codex:gpt-6-sol frontier, ateam's reference table ranks it workhorse", "lacks 1 entries of ateam's reference table: codex:gpt-6-luna"} {
			if !strings.Contains(got, want) {
				t.Errorf("warnings %q lack %q", got, want)
			}
		}
		if after, _ := os.ReadFile(filepath.Join(root, reviewPolicyPath)); string(after) != string(before) {
			t.Error("the check rewrote the policy")
		}
	})
	t.Run("no policy", func(t *testing.T) {
		if w := CheckReferenceTiers(t.TempDir()); w != nil {
			t.Fatalf("want nil, got %q", w)
		}
	})
}

// spec: model-review / Doctor checks the model table
func TestCheckHostConfigModels(t *testing.T) {
	root, home, codexHome := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", codexHome)
	tiersPolicy(t, root, []string{"claude:opus", "codex:gpt-6-astra"}, []string{"codex:gpt-6-sol"}, []string{"gemini:gemini-4-hydrogen"})
	writeFiles(t, root, map[string]string{
		".claude/settings.json":   `{"model": "opus[1m]"}`,
		".claude/agents/a.md":     "---\nname: a\nmodel: inherit\n---\nbody\n",
		".claude/agents/b.md":     "---\nname: b\nmodel: mystery\n---\n",
		".claude/agents/c.md":     "no frontmatter\nmodel: also-mystery\n",
		".gemini/settings.json":   `{"model": {"name": "gemini-9-ultra"}}`,
		".codex/config.toml":      "model = \"gpt-6-sol\"\n",
		"unrelated/settings.json": `{"model": "ignored"}`,
	})
	writeFiles(t, codexHome, map[string]string{"config.toml": "model = \"gpt-6.2-astra\"\n[profiles.judge]\nmodel = \"gpt-6-astra\"\n[profiles.old]\nmodel = \"gpt-4o\"\n"})
	writeFiles(t, home, map[string]string{".gemini/settings.json": `{"model": "gemini-4-hydrogen"}`})

	got := CheckHostConfigModels(root)
	wants := []string{"b.md names claude:mystery", "config.toml names codex:gpt-6.2-astra", "[profiles.old] names codex:gpt-4o", "settings.json names gemini:gemini-9-ultra"}
	if len(got) != len(wants) {
		t.Fatalf("want %d warnings, got %d: %q", len(wants), len(got), got)
	}
	for _, want := range wants {
		if !strings.Contains(joined(got), want) {
			t.Errorf("warnings %q lack %q", got, want)
		}
	}
}

// providerServer serves canned model lists and counts requests per provider.
func providerServer(t *testing.T, hits map[string]*atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/models" && r.Header.Get("x-api-key") != "":
			hits["claude"].Add(1)
			if r.URL.Query().Get("after_id") == "" {
				_, _ = w.Write([]byte(`{"data":[{"id":"claude-opus-5-5"}],"has_more":true,"last_id":"claude-opus-5-5"}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"claude-fable-5-2"},{"id":"claude-opus-4-1"}],"has_more":false}`))
		case r.URL.Path == "/v1/models":
			if r.Header.Get("Authorization") != "Bearer sk-secret-openai" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			hits["codex"].Add(1)
			_, _ = w.Write([]byte(`{"data":[{"id":"gpt-6-astra"},{"id":"gpt-6.2-astra"},{"id":"gpt-5"},{"id":"gpt-4o"},{"id":"gpt-5.9-astra"},{"id":"gpt-7"}]}`))
		case r.URL.Path == "/v1beta/models" && r.Header.Get("x-goog-api-key") == "gm-secret-gemini" && r.URL.Query().Get("pageSize") == "1000":
			hits["gemini"].Add(1)
			if r.URL.Query().Get("pageToken") == "" {
				_, _ = w.Write([]byte(`{"models":[{"name":"models/gemini-4-carbon"},{"name":"models/gemini-3-carbon"}],"nextPageToken":"p2"}`))
				return
			}
			if r.URL.Query().Get("pageToken") != "p2" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"models":[{"name":"models/gemini-4.1-carbon"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

// spec: model-review / Doctor checks the model table
func TestCheckProviderModels(t *testing.T) {
	hits := map[string]*atomic.Int32{"claude": {}, "codex": {}, "gemini": {}}
	srv := providerServer(t, hits)
	defer srv.Close()
	ep := ModelEndpoints{Anthropic: srv.URL, OpenAI: srv.URL, Gemini: srv.URL}
	t.Setenv("ANTHROPIC_API_KEY", "sk-secret-anthropic")
	t.Setenv("OPENAI_API_KEY", "sk-secret-openai")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "gm-secret-gemini")
	root := t.TempDir()
	tiersPolicy(t, root, []string{"claude:opus", "claude:claude-opus-5-5", "claude:claude-fable-5-1", "codex:gpt-6-astra", "gemini:gemini-4-carbon"}, []string{"codex:gpt-6-sol"}, []string{"codex:gpt-5.4"})
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	status, warnings := CheckProviderModels(context.Background(), root, srv.Client(), ep, now)
	got := joined(warnings)
	for _, want := range []string{
		"serves gpt-6.2-astra, newer than codex:gpt-6-astra",
		"serves claude-fable-5-2, newer than claude:claude-fable-5-1",
		"lists codex:gpt-6-sol, which " + srv.URL + "/v1/models does not serve",
		"lists claude:claude-fable-5-1, which",
		"serves gemini-4.1-carbon, newer than gemini:gemini-4-carbon",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("warnings %q lack %q", got, want)
		}
	}
	for _, unwanted := range []string{"gpt-5,", "gpt-5 ", "gpt-4o", "gpt-5.9-astra", "gpt-7", "claude-opus-4-1", "gemini-3-carbon", "models/", "lists gemini:", "claude:opus,", "lists claude:opus "} {
		if strings.Contains(got, unwanted) {
			t.Errorf("warnings %q mention %q", got, unwanted)
		}
	}
	if status["gemini"] != "fetched (3 models)" {
		t.Errorf("gemini status %q", status["gemini"])
	}
	if hits["claude"].Load() != 2 || hits["codex"].Load() != 1 || hits["gemini"].Load() != 2 {
		t.Fatalf("want 2 claude pages, 1 codex request and 2 gemini pages, got %d, %d and %d", hits["claude"].Load(), hits["codex"].Load(), hits["gemini"].Load())
	}
	cache, err := os.ReadFile(filepath.Join(root, modelsCachePath))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cache), "-secret-") || strings.Contains(got, "-secret-") {
		t.Fatal("a key reached the cache or the warnings")
	}

	_, again := CheckProviderModels(context.Background(), root, srv.Client(), ep, now.Add(23*time.Hour))
	if hits["claude"].Load() != 2 || hits["codex"].Load() != 1 || hits["gemini"].Load() != 2 {
		t.Fatalf("a fresh cache made requests: %d claude, %d codex, %d gemini", hits["claude"].Load(), hits["codex"].Load(), hits["gemini"].Load())
	}
	if joined(again) != got {
		t.Errorf("cached run warned differently:\n%s\nvs\n%s", joined(again), got)
	}
	CheckProviderModels(context.Background(), root, srv.Client(), ep, now.Add(25*time.Hour))
	if hits["codex"].Load() != 2 {
		t.Fatalf("a stale cache made no request: %d codex", hits["codex"].Load())
	}
}

// spec: model-review / Doctor checks the model table
func TestCheckRecentPRModels(t *testing.T) {
	// unmergedPage is a full page of closed, unmerged pull requests: on both forges a run of these can push every
	// merged pull request past the first page.
	unmergedPage := func(n int) []map[string]any {
		var page []map[string]any
		for i := range n {
			page = append(page, map[string]any{"number": 1000 + i, "body": "implemented-by: codex (gpt-9-nova, high)", "merged_at": nil})
		}
		return page
	}
	page2 := []map[string]any{
		{"number": 9, "body": "implemented-by: codex (gpt-9-nova, high)", "merged_at": nil},
		{"number": 6, "body": "implemented-by: codex (gpt-6.2-astra, high)", "merged_at": "2026-11-27T00:00:00Z"},
		{"number": 7, "body": "x\nimplemented-by: codex (gpt-6.2-astra, high)\r\nreviewed-by: claude (opus, high) and gemini (gemini-9-ultra, high)\n", "merged_at": "2026-11-28T00:00:00Z"},
	}
	for _, tc := range []struct{ provider, path, sizeParam string }{
		{"github", "/repos/o/r/pulls", "per_page"},
		{"gitea", "/api/v1/repos/o/r/pulls", "limit"},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			var requests atomic.Int32
			allUnmerged := false
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path || r.Header.Get("Authorization") != "token tok" {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				requests.Add(1)
				size, _ := strconv.Atoi(r.URL.Query().Get(tc.sizeParam))
				var body any = unmergedPage(size)
				if r.URL.Query().Get("page") == "2" && !allUnmerged {
					body = page2
				}
				_ = json.NewEncoder(w).Encode(body)
			}))
			defer srv.Close()
			root := t.TempDir()
			tiersPolicy(t, root, []string{"claude:opus"}, []string{"codex:gpt-6-sol"}, []string{"gemini:gemini-4-hydrogen"})
			target := ForgeTarget{Provider: tc.provider, BaseURL: srv.URL, Owner: "o", Repo: "r", Token: "tok"}

			status, warnings := CheckRecentPRModels(context.Background(), root, srv.Client(), target)
			if status != "read 2 merged pull requests" || requests.Load() != 2 {
				t.Errorf("status %q after %d requests, want 2 merged read over 2 pages", status, requests.Load())
			}
			want := []string{"PR #7 names codex:gpt-6.2-astra", "PR #7 names gemini:gemini-9-ultra"}
			if len(warnings) != len(want) {
				t.Fatalf("want %d warnings, got %q", len(want), warnings)
			}
			for i, w := range want {
				if !strings.HasPrefix(warnings[i], w) {
					t.Errorf("warning %d = %q, want prefix %q", i, warnings[i], w)
				}
			}

			allUnmerged, before := true, requests.Load()
			status, warnings = CheckRecentPRModels(context.Background(), root, srv.Client(), target)
			if !strings.Contains(status, "read 0 merged pull requests (incomplete: stopped after 5 pages") || requests.Load()-before != 5 || len(warnings) != 0 {
				t.Errorf("all-unmerged forge: status %q, %d requests, warnings %q", status, requests.Load()-before, warnings)
			}
		})
	}
	if s, _ := CheckRecentPRModels(context.Background(), t.TempDir(), http.DefaultClient, ForgeTarget{}); !strings.HasPrefix(s, "not checked") {
		t.Errorf("no policy status %q", s)
	}
	root := t.TempDir()
	tiersPolicy(t, root, []string{"claude:opus"}, []string{"codex:gpt-6-sol"}, []string{"gemini:gemini-4-hydrogen"})
	if s, _ := CheckRecentPRModels(context.Background(), root, http.DefaultClient, ForgeTarget{Provider: "github", BaseURL: "http://example.com", Owner: "o", Repo: "r", Token: "tok"}); s != "not checked: forge base URL is not HTTPS" {
		t.Errorf("plain-http forge status %q", s)
	}
}

type refuseAll struct{ sent int }

func (r *refuseAll) RoundTrip(*http.Request) (*http.Response, error) {
	r.sent++
	return nil, errors.New("a request was sent")
}

// doctor --models sends nothing to GitHub as a Gitea, nor when GitHub is chosen over a gitea-named origin (#823).
//
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestRecentPRModelsForgeRefusals(t *testing.T) {
	root := t.TempDir()
	tiersPolicy(t, root, []string{"claude:opus"}, []string{"codex:gpt-6-sol"}, []string{"gemini:gemini-4-hydrogen"})
	for _, tc := range []struct {
		forge, want string
		target      ForgeTarget
	}{
		{"gitea", "not checked: the Gitea address is GitHub's", ForgeTarget{Provider: "gitea", BaseURL: "https://github.com", Owner: "o", Repo: "r", Token: "tok"}},
		{"github", "not checked: ATEAM_FORGE is github, but origin", ForgeTarget{Provider: "github", BaseURL: "https://api.github.com", Token: "tok"}},
	} {
		t.Setenv("ATEAM_FORGE", tc.forge)
		rt := &refuseAll{}
		if s, _ := CheckRecentPRModels(context.Background(), root, &http.Client{Transport: rt}, tc.target); !strings.HasPrefix(s, tc.want) || rt.sent != 0 {
			t.Errorf("ATEAM_FORGE=%s: status %q after %d requests, want prefix %q and none", tc.forge, s, rt.sent, tc.want)
		}
	}
}

// spec: model-review / Doctor checks the model table
func TestCheckProviderModelsNoKey(t *testing.T) {
	for _, k := range []string{"ANTHROPIC_API_KEY", "OPENAI_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY"} {
		t.Setenv(k, "")
	}
	root := t.TempDir()
	tiersPolicy(t, root, []string{"claude:opus"}, []string{"codex:gpt-6-sol"}, []string{"gemini:gemini-4-hydrogen"})
	status, warnings := CheckProviderModels(context.Background(), root, http.DefaultClient, ModelEndpoints{}, time.Now())
	for _, p := range modelProviders {
		if status[p] != "not checked: no key" {
			t.Errorf("%s status %q", p, status[p])
		}
	}
	if len(warnings) != 0 {
		t.Errorf("warnings %q", warnings)
	}
	if _, err := os.Stat(filepath.Join(root, modelsCachePath)); !os.IsNotExist(err) {
		t.Errorf("a run with no key wrote the cache: %v", err)
	}
}

// spec: model-review / Doctor checks the model table
func TestModelFamily(t *testing.T) {
	for _, tc := range []struct {
		id, stem string
		version  []int
	}{
		{"gpt-6.2-astra", "gpt-astra", []int{6, 2}},
		{"GPT-6 Astra", "gpt-astra", []int{6}},
		{"claude-haiku-4-5-20251001", "claude-haiku", []int{4, 5}},
		{"gpt-4o", "gpt-4o", nil},
		{"opus", "opus", nil},
	} {
		stem, v := modelFamily(tc.id)
		if stem != tc.stem || !slices.Equal(v, tc.version) {
			t.Errorf("modelFamily(%q) = %q %v, want %q %v", tc.id, stem, v, tc.stem, tc.version)
		}
	}
}

// spec: model-review / Doctor checks the model table
func TestCheckRecentPRModelsMergeOrder(t *testing.T) {
	pr := func(n int, model, merged, updated string) map[string]any {
		m := map[string]any{"number": n, "body": "implemented-by: codex (" + model + ", high)", "updated_at": updated, "merged_at": nil}
		if merged != "" {
			m["merged_at"] = merged
		}
		return m
	}
	for _, tc := range []struct{ provider, path, sizeParam string }{
		{"github", "/repos/o/r/pulls", "per_page"},
		{"gitea", "/api/v1/repos/o/r/pulls", "limit"},
	} {
		// A full first page of 20 January merges commented on today hides PR #900, merged this morning, on page 2.
		t.Run(tc.provider+" old merges updated today", func(t *testing.T) {
			pages := func(page, size int) []map[string]any {
				if page == 2 {
					return []map[string]any{pr(900, "gpt-6.2-astra", "2026-11-29T10:00:00Z", "2026-11-29T10:00:00Z")}
				}
				var out []map[string]any
				for i := range size {
					merged := ""
					if i < 20 {
						merged = "2026-01-01T00:00:00Z"
					}
					out = append(out, pr(100+i, "gpt-6-sol", merged, "2026-11-29T11:00:00Z"))
				}
				return out
			}
			status, warnings, requests := runMergeOrder(t, tc.path, tc.sizeParam, tc.provider, pages)
			if status != "read 20 merged pull requests" || requests != 2 || len(warnings) != 1 || !strings.HasPrefix(warnings[0], "PR #900 names codex:gpt-6.2-astra") {
				t.Errorf("recent merge omitted: status %q, %d requests, warnings %q", status, requests, warnings)
			}
		})
		// 20 merges this morning, then pull requests last updated before the oldest of them: page 2 cannot hold a
		// later merge, so the scan stops after one request. One time carries a zone offset, as Gitea may send.
		t.Run(tc.provider+" proof stops the scan", func(t *testing.T) {
			pages := func(_, size int) []map[string]any {
				var out []map[string]any
				for i := range size {
					switch {
					case i == 0:
						out = append(out, pr(100, "gpt-9-nova", "2026-11-29T12:00:00+02:00", "2026-11-29T10:30:00Z"))
					case i < 20:
						out = append(out, pr(100+i, "gpt-6-sol", "2026-11-29T10:00:00Z", "2026-11-29T10:00:00Z"))
					default:
						out = append(out, pr(100+i, "gpt-6-sol", "", "2026-11-29T09:00:00Z"))
					}
				}
				return out
			}
			status, warnings, requests := runMergeOrder(t, tc.path, tc.sizeParam, tc.provider, pages)
			if status != "read 20 merged pull requests" || requests != 1 || len(warnings) != 1 || !strings.HasPrefix(warnings[0], "PR #100 names codex:gpt-9-nova") {
				t.Errorf("status %q, %d requests, warnings %q; want one request and the PR #100 warning", status, requests, warnings)
			}
		})
	}
}

func runMergeOrder(t *testing.T, path, sizeParam, provider string, pages func(page, size int) []map[string]any) (string, []string, int32) {
	t.Helper()
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		requests.Add(1)
		size, _ := strconv.Atoi(r.URL.Query().Get(sizeParam))
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		_ = json.NewEncoder(w).Encode(pages(page, size))
	}))
	defer srv.Close()
	root := t.TempDir()
	tiersPolicy(t, root, []string{"claude:opus"}, []string{"codex:gpt-6-sol"}, []string{"gemini:gemini-4-hydrogen"})
	status, warnings := CheckRecentPRModels(context.Background(), root, srv.Client(), ForgeTarget{Provider: provider, BaseURL: srv.URL, Owner: "o", Repo: "r"})
	return status, warnings, requests.Load()
}
