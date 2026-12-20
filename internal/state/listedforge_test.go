package state

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ListedForge is the choice a refresh makes, read without saving: a committed list, else a saved one, else none. A forge
// only remembered from a sync, or the copy of a removed committed list, is no choice, and settings or a cache that
// cannot be read is an error, never "no list" (#821).
//
// spec: openspec/specs/model-review/spec.md#Requirement: Review request spec
func TestListedForge(t *testing.T) {
	const giteaOrigin, githubOrigin = "https://gitea.example.test/o/b.git", "https://github.com/o/b.git"
	gt := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://listed.example.test", Owner: "o", Repo: "a"}
	gh := ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com", Owner: "o", Repo: "a"}
	const (
		gtJSON    = `{"provider":"gitea","base_url":"https://listed.example.test","owner":"o","repo":"a"}`
		ghJSON    = `{"provider":"github","base_url":"https://api.github.com","owner":"o","repo":"a"}`
		otherJSON = `{"provider":"gitea","base_url":"https://other.example.test","owner":"x","repo":"y"}`
	)
	list := func(forges ...string) string { return `{"version":1,"forges":[` + strings.Join(forges, ",") + `]}` }
	for _, tc := range []struct {
		name, origin, forge string
		settings, cache     string
		want                *ForgeConfig // nil for no list
		err                 string
	}{
		{name: "nothing", origin: giteaOrigin},
		{name: "no origin either"},
		{name: "committed", origin: giteaOrigin, settings: list(gtJSON), want: &gt},
		{name: "committed, no origin", settings: list(gtJSON), want: &gt},
		{name: "committed over saved", origin: giteaOrigin, settings: list(gtJSON), cache: `{"forges_configured":true,"forge":` + otherJSON + `,"forges":[` + otherJSON + `]}`, want: &gt},
		{name: "committed over a damaged cache", origin: giteaOrigin, settings: list(gtJSON), cache: "{nope", want: &gt},
		{name: "committed both, gitea origin", origin: giteaOrigin, settings: list(ghJSON, gtJSON), want: &gt},
		{name: "committed both, github.com origin", origin: githubOrigin, settings: list(gtJSON, ghJSON), want: &gh},
		{name: "committed both, no origin: the first", settings: list(gtJSON, ghJSON), want: &gt},
		{name: "committed both, ATEAM_FORGE picks", origin: githubOrigin, forge: "gitea", settings: list(ghJSON, gtJSON), want: &gt},
		{name: "committed gitea alone, ATEAM_FORGE github", origin: giteaOrigin, forge: "github", settings: list(gtJSON), want: &gt},
		{name: "committed github alone, gitea origin", origin: giteaOrigin, settings: list(ghJSON), want: &gh},
		{name: "saved", origin: giteaOrigin, cache: `{"forges_configured":true,"forge":` + gtJSON + `,"forges":[` + gtJSON + `]}`, want: &gt},
		{name: "saved, settings without a list", origin: giteaOrigin, settings: `{"version":1}`, cache: `{"forges_configured":true,"forge":` + gtJSON + `,"forges":[` + gtJSON + `]}`, want: &gt},
		{name: "saved both, its active one", origin: giteaOrigin, cache: `{"forges_configured":true,"forge":` + ghJSON + `,"forges":[` + gtJSON + `,` + ghJSON + `]}`, want: &gh},
		{name: "restored", origin: giteaOrigin, cache: `{"forges_configured":true,"forges_from_settings":true,"forge":` + otherJSON + `,"forges":[` + otherJSON + `],"board_forges":{"forge":` + gtJSON + `,"forges":[` + gtJSON + `]}}`, want: &gt},
		{name: "copy of a removed list", origin: giteaOrigin, cache: `{"forges_configured":true,"forges_from_settings":true,"forge":` + otherJSON + `,"forges":[` + otherJSON + `]}`},
		{name: "remembered from a sync", origin: giteaOrigin, cache: `{"forge":` + otherJSON + `,"forges":[` + otherJSON + `]}`},
		{name: "damaged cache", origin: giteaOrigin, cache: `{"cards":"invalid","forges_configured":true,"forge":` + gtJSON + `,"forges":[` + gtJSON + `]}`},
		{name: "invalid settings", origin: giteaOrigin, settings: `{"version":1,"forges":[]}`, err: ".agents/ateam.json"},
		{name: "cache cannot be opened", origin: giteaOrigin, cache: "a directory", err: "read state cache"},
		{name: "committed, cache cannot be opened", origin: giteaOrigin, settings: list(gtJSON), cache: "a directory", err: "read state cache"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range []string{"GITEA_URL", "GITHUB_API_URL"} {
				t.Setenv(k, "")
			}
			t.Setenv("ATEAM_FORGE", tc.forge)
			root := t.TempDir()
			gitOrigin(t, root, "init", "-q")
			if tc.origin != "" {
				gitOrigin(t, root, "remote", "add", "origin", tc.origin)
			}
			write := func(name, content string) {
				p := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.settings != "" {
				write(SettingsPath, tc.settings)
			}
			switch tc.cache {
			case "":
			case "a directory":
				write(".ateam/state.json/file", "")
			default:
				write(".ateam/state.json", tc.cache)
			}
			got, ok, err := ListedForge(context.Background(), root)
			switch {
			case tc.err != "":
				if err == nil || !strings.Contains(err.Error(), tc.err) || ok || got != (ForgeConfig{}) {
					t.Fatalf("got %+v, %v, %v; want an error naming %q", got, ok, err, tc.err)
				}
				return
			case tc.want == nil:
				if err != nil || ok || got != (ForgeConfig{}) {
					t.Fatalf("got %+v, %v, %v; want no list", got, ok, err)
				}
			default:
				if err != nil || !ok || got != *tc.want {
					t.Fatalf("got %+v, %v, %v; want %+v", got, ok, err, *tc.want)
				}
			}
			names, _ := filepath.Glob(filepath.Join(root, ".ateam", "*"))
			names = slices.DeleteFunc(names, func(n string) bool { return strings.Contains(n, "state.json.corrupt-") })
			if tc.cache == "" {
				if len(names) != 0 {
					t.Fatalf("files %q were written", names)
				}
				return
			}
			if data, err := os.ReadFile(CacheFilePath(root)); err != nil || string(data) != tc.cache || len(names) != 1 {
				t.Fatalf("files %q, cache now %q, %v; want it unchanged", names, data, err)
			}
		})
	}
}
