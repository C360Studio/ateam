package bootstrap

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

// spec: model-review / Doctor checks the model table
func TestCheckProviderModels(t *testing.T) {
	hits := map[string]*atomic.Int32{"claude": {}, "codex": {}}
	srv := providerServer(t, hits)
	defer srv.Close()
	ep := ModelEndpoints{Anthropic: srv.URL, OpenAI: srv.URL, Gemini: srv.URL}
	t.Setenv("ANTHROPIC_API_KEY", "sk-secret-anthropic")
	t.Setenv("OPENAI_API_KEY", "sk-secret-openai")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")
	root := t.TempDir()
	tiersPolicy(t, root, []string{"claude:opus", "claude:claude-opus-5-5", "claude:claude-fable-5-1", "codex:gpt-6-astra"}, []string{"codex:gpt-6-sol"}, []string{"codex:gpt-5.4"})
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	status, warnings := CheckProviderModels(context.Background(), root, srv.Client(), ep, now)
	got := joined(warnings)
	for _, want := range []string{
		"serves gpt-6.2-astra, newer than codex:gpt-6-astra",
		"serves claude-fable-5-2, newer than claude:claude-fable-5-1",
		"lists codex:gpt-6-sol, which " + srv.URL + "/v1/models does not serve",
		"lists claude:claude-fable-5-1, which",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("warnings %q lack %q", got, want)
		}
	}
	for _, unwanted := range []string{"gpt-5,", "gpt-5 ", "gpt-4o", "gpt-5.9-astra", "gpt-7", "claude-opus-4-1", "claude:opus,", "lists claude:opus "} {
		if strings.Contains(got, unwanted) {
			t.Errorf("warnings %q mention %q", got, unwanted)
		}
	}
	if status["gemini"] != "not checked: no key" {
		t.Errorf("gemini status %q", status["gemini"])
	}
	if hits["claude"].Load() != 2 || hits["codex"].Load() != 1 {
		t.Fatalf("want 2 claude pages and 1 codex request, got %d and %d", hits["claude"].Load(), hits["codex"].Load())
	}
	cache, err := os.ReadFile(filepath.Join(root, modelsCachePath))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cache), "sk-secret") || strings.Contains(got, "sk-secret") {
		t.Fatal("a key reached the cache or the warnings")
	}

	_, again := CheckProviderModels(context.Background(), root, srv.Client(), ep, now.Add(23*time.Hour))
	if hits["claude"].Load() != 2 || hits["codex"].Load() != 1 {
		t.Fatalf("a fresh cache made requests: %d claude, %d codex", hits["claude"].Load(), hits["codex"].Load())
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
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/o/r/pulls" || r.Header.Get("Authorization") != "token tok" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`[
 {"number": 9, "body": "implemented-by: codex (gpt-9-nova, high)", "merged_at": null},
 {"number": 7, "body": "x\nimplemented-by: codex (gpt-6.2-astra, high)\r\nreviewed-by: claude (opus, high) and gemini (gemini-9-ultra, high)\n", "merged_at": "2026-11-28T00:00:00Z"},
 {"number": 6, "body": "implemented-by: codex (gpt-6.2-astra, high)", "merged_at": "2026-11-27T00:00:00Z"}
]`))
	}))
	defer srv.Close()
	root := t.TempDir()
	tiersPolicy(t, root, []string{"claude:opus"}, []string{"codex:gpt-6-sol"}, []string{"gemini:gemini-4-hydrogen"})
	status, warnings := CheckRecentPRModels(context.Background(), root, srv.Client(), ForgeTarget{Provider: "github", BaseURL: srv.URL, Owner: "o", Repo: "r", Token: "tok"})
	if status != "read 2 merged pull requests" {
		t.Errorf("status %q", status)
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
	if s, _ := CheckRecentPRModels(context.Background(), root, srv.Client(), ForgeTarget{Provider: "github", BaseURL: "http://example.com", Owner: "o", Repo: "r", Token: "tok"}); s != "not checked: forge base URL is not HTTPS" {
		t.Errorf("plain-http forge status %q", s)
	}
}
