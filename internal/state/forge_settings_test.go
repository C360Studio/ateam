package state

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

func installForgeCLI(t *testing.T, name, body string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	t.Setenv("FORGE_CALL_LOG", log)
	// writeFake prewarms the fake outside the sync deadline, and its prewarm exits before the log line (#248).
	writeFake(t, filepath.Join(dir, name), "printf '%s\\n' \"$*\" >> \"$FORGE_CALL_LOG\"\n"+body)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// ghEmptyLists answers every gh list with no items and fails the open-issue attempt with comments, so the
// comment-free fallback always runs and readListCalls sees the same four list calls on every sync.
const ghEmptyLists = "case \"$*\" in *comments*) exit 1;; esac\nprintf '[]'\n"

// saveForge leaves st as an earlier release's board did when someone chose a forge there: a saved list, which refresh
// keeps (#807 D4).
func saveForge(st *State, cfg ForgeConfig) error {
	cfg, err := normalizeForgeConfig(cfg)
	if err != nil {
		return err
	}
	st.preserveActiveForgeSync()
	kept := slices.DeleteFunc(MergeConfiguredForges(st.Forge, st.Forges), func(f ForgeConfig) bool { return f.Provider == cfg.Provider })
	st.Forges, st.ForgesConfigured = append(kept, cfg), true
	if st.Forge.Provider == "" || st.Forge.Provider == ForgeLocal || st.Forge.Provider == cfg.Provider {
		st.Forge = cfg
	}
	st.BoardSyncedAt = st.SyncedAtFor(st.Forge)
	return nil
}

// saveNoForge leaves st as that board did when its only forge was removed.
func saveNoForge(st *State) error {
	st.preserveActiveForgeSync()
	st.Forge, st.Forges, st.ForgesConfigured = ForgeConfig{Provider: ForgeLocal}, nil, true
	st.BoardSyncedAt = st.SyncedAtFor(st.Forge)
	return nil
}

// readListCalls returns the logged comment-free list calls, in log order, and every logged call. The attempt with
// comments runs under half of any parent deadline, and on a loaded machine its fake can be killed before the shell
// logs anything, so it is left out of counts; its line, when present, is still in all (#164).
func readListCalls(t *testing.T, log string) (lists, all []string) {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	all = strings.Split(strings.TrimSpace(string(data)), "\n")
	for _, call := range all {
		// The milestones read (#416) is not a board list.
		if !strings.Contains(call, "comments") && !strings.Contains(call, "/milestones?") {
			lists = append(lists, call)
		}
	}
	return lists, all
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestConfiguredGitHubTarget(t *testing.T) {
	log := installForgeCLI(t, "gh", ghEmptyLists)
	_, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "chosen", Repo: "target"})
	if err != nil {
		t.Fatal(err)
	}
	lists, all := readListCalls(t, log)
	var kinds []string
	for _, call := range lists {
		f := strings.Fields(call)
		if len(f) < 4 {
			t.Fatalf("malformed call %q", call)
		}
		kinds = append(kinds, f[0]+" "+f[3])
	}
	sort.Strings(kinds)
	if want := []string{"issue closed", "issue open", "pr closed", "pr open"}; !reflect.DeepEqual(kinds, want) {
		t.Fatalf("list calls = %q, want open issue fallback, closed issue, and open+closed PR lists", lists)
	}
	for _, call := range all {
		if !strings.Contains(call, "--repo github.com/chosen/target") {
			t.Errorf("configured target missing from call: %s", call)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGitHubSyncExpandsIssueComments(t *testing.T) {
	// With no parent deadline the comments attempt gets ghIssueCommentTimeout. Raise it so a loaded race suite cannot
	// push the fake past the bound and into the comment-free fallback (#188); the budget tests own the timing.
	saved := ghIssueCommentTimeout
	ghIssueCommentTimeout = time.Minute
	t.Cleanup(func() { ghIssueCommentTimeout = saved })
	installForgeCLI(t, "gh", "case \"$*\" in *comments*) printf '[{\"number\":7,\"title\":\"Pick a store\",\"state\":\"OPEN\",\"comments\":[{\"body\":\"Decision: X\"}]}]'; exit 0;; esac\nprintf '[]'\n")
	cards, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "chosen", Repo: "target"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].Number != 7 || cards[0].Decision != "Decision: X" {
		t.Fatalf("cards = %+v, want issue #7 with Decision from its comment", cards)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestConfiguredGitHubHostRefusal(t *testing.T) {
	log := installForgeCLI(t, "gh", "printf '[]'\n")
	_, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://github.example/api/v3", Owner: "chosen", Repo: "target"})
	if err == nil {
		t.Fatal("unsupported GitHub host was accepted")
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatal("gh invoked for unsupported host")
	}
}

type refusedForgeTransport struct{}

func (refusedForgeTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusForbidden, Body: io.NopCloser(strings.NewReader("forbidden"))}, nil
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestExplicitGiteaFailureDoesNotFallback(t *testing.T) {
	log := installForgeCLI(t, "tea", "printf '[]'\n")
	original := http.DefaultTransport
	http.DefaultTransport = refusedForgeTransport{}
	t.Cleanup(func() { http.DefaultTransport = original })
	_, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitea, BaseURL: "https://forge.example", Owner: "chosen", Repo: "target"})
	if err == nil {
		t.Fatal("explicit Gitea failure was hidden by fallback")
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatal("tea was run for an explicit Gitea target")
	}
}

// A Gitea forge with no target errors and never runs tea, whose JSON is table text, not the API payload (#508).
//
// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGiteaWithoutTargetDoesNotCallTea(t *testing.T) {
	log := installForgeCLI(t, "tea", "printf '[]'\n")
	cards, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitea})
	if err == nil || !strings.Contains(err.Error(), "GITEA_URL") || !strings.Contains(err.Error(), "saved forge settings") {
		t.Fatalf("err = %v, want one naming GITEA_URL and saved forge settings", err)
	}
	if len(cards) != 0 {
		t.Fatalf("cards = %v, want none", cards)
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatal("tea was run for a Gitea forge with no target")
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestForgeConfigurationValidation(t *testing.T) {
	valid := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://forge.example", Owner: "chosen", Repo: "target"}
	for _, tc := range []struct{ name, field, value string }{
		{"scheme", "url", "file:///tmp/forge"}, {"userinfo", "url", "https://user:pass@forge.example"}, {"query", "url", "https://forge.example?token=secret"}, {"fragment", "url", "https://forge.example#fragment"}, {"relative", "url", "/forge"},
		{"slash owner", "owner", "../other"}, {"dot owner", "owner", ".."}, {"query repo", "repo", "repo?x=y"}, {"encoded slash", "repo", "a%2fb"}, {"backslash", "repo", `a\b`}, {"space", "owner", "two words"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			switch tc.field {
			case "url":
				cfg.BaseURL = tc.value
			case "owner":
				cfg.Owner = tc.value
			case "repo":
				cfg.Repo = tc.value
			}
			if _, err := normalizeForgeConfig(cfg); err == nil {
				t.Errorf("invalid configuration accepted: %+v", cfg)
			}
		})
	}
	if _, err := normalizeForgeConfig(valid); err != nil {
		t.Fatalf("valid configuration rejected: %v", err)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestResolveForgeDoesNotRelabel(t *testing.T) {
	cfg := ForgeConfig{Provider: ForgeGitHub, Owner: "chosen", Repo: "target"}
	st := &State{Forge: cfg, Forges: []ForgeConfig{cfg}}
	for _, p := range []ForgeProvider{"unknown", ForgeGitea} {
		if got := st.ResolveForge(p); got != (ForgeConfig{}) {
			t.Errorf("unconfigured provider %q borrowed config: %+v", p, got)
		}
	}
	if got := st.ResolveForge(""); got != cfg {
		t.Errorf("default config = %+v", got)
	}
}

// spec: harness / Durable shared state and handoff checkpoint
// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestForgeRemovalPersistsAcrossRefresh(t *testing.T) {
	t.Setenv("ATEAM_FORGE", "")
	t.Setenv("GITEA_URL", "")
	t.Setenv("GITHUB_API_URL", "")
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"remote", "add", "origin", "https://github.com/origin/repo.git"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	st, err := Refresh(context.Background(), root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Forges) != 1 {
		t.Fatalf("origin not detected: %+v", st.Forges)
	}
	if _, err := Update(root, saveNoForge); err != nil {
		t.Fatal(err)
	}
	log := installForgeCLI(t, "gh", ghEmptyLists)
	for _, syncRemote := range []bool{false, true} {
		st, err = Refresh(context.Background(), root, syncRemote)
		if err != nil {
			t.Fatal(err)
		}
		if len(st.Forges) != 0 || st.Forge.Provider != ForgeLocal {
			t.Fatalf("removed origin reappeared: %+v / %+v", st.Forge, st.Forges)
		}
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatal("removed forge was synced")
	}
	cfg := ForgeConfig{Provider: ForgeGitHub, Owner: "replacement", Repo: "repo"}
	if _, err := Update(root, func(st *State) error { return saveForge(st, cfg) }); err != nil {
		t.Fatal(err)
	}
	st, err = Refresh(context.Background(), root, true)
	if err != nil {
		t.Fatal(err)
	}
	if st.Forge.Owner != "replacement" {
		t.Fatalf("explicit target replaced by origin: %+v", st.Forge)
	}
	lists, _ := readListCalls(t, log)
	if strings.Count(strings.Join(lists, "\n"), "--repo github.com/replacement/repo") != 4 {
		t.Fatalf("refresh did not sync configured target: %q", lists)
	}
}

// spec: harness / Durable shared state and handoff checkpoint
// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestAutomaticForgeTracksOriginChanges(t *testing.T) {
	t.Setenv("ATEAM_FORGE", "")
	t.Setenv("GITEA_URL", "")
	t.Setenv("GITHUB_API_URL", "")
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init")
	git("remote", "add", "origin", "https://gitea.example/other/repo.git")
	if _, err := Refresh(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	log := installForgeCLI(t, "gh", ghEmptyLists)
	for _, owner := range []string{"original", "changed"} {
		git("remote", "set-url", "origin", "https://github.com/"+owner+"/repo.git")
		st, err := Refresh(context.Background(), root, true)
		if err != nil {
			t.Fatal(err)
		}
		want := ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com", Owner: owner, Repo: "repo"}
		if st.Forge != want || st.ResolveForge(ForgeGitHub) != want {
			t.Fatalf("automatic target did not follow origin: primary=%+v, configured=%+v, want=%+v", st.Forge, st.ResolveForge(ForgeGitHub), want)
		}
		other := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://gitea.example", Owner: "other", Repo: "repo"}
		if st.ResolveForge(ForgeGitea) != other || len(st.Forges) != 2 {
			t.Fatalf("other provider changed: %+v", st.Forges)
		}
		if st.ForgesConfigured {
			t.Fatal("automatic refresh became explicit configuration")
		}
	}
	for _, args := range [][]string{{"remote", "remove", "origin"}, {"remote", "add", "origin", filepath.Join(root, "local-repository")}} {
		git(args...)
		st, err := Refresh(context.Background(), root, false)
		if err != nil {
			t.Fatal(err)
		}
		if st.Forge.Provider != ForgeLocal {
			t.Fatalf("local origin retained automatic remote target: %+v", st.Forge)
		}
		if st.ResolveForge(ForgeGitHub).Owner != "changed" || len(st.Forges) != 2 {
			t.Fatalf("cached provider entries disappeared: %+v", st.Forges)
		}
		if _, err := Refresh(context.Background(), root, true); err != nil {
			t.Fatal(err)
		}
		if lists, _ := readListCalls(t, log); len(lists) != 8 {
			t.Fatalf("local origin triggered remote sync: %q", lists)
		}
	}
	pinned := ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com", Owner: "pinned", Repo: "repo"}
	if _, err := Update(root, func(st *State) error { return saveForge(st, pinned) }); err != nil {
		t.Fatal(err)
	}
	git("remote", "set-url", "origin", "https://github.com/ignored/repo.git")
	st, err := Refresh(context.Background(), root, true)
	if err != nil {
		t.Fatal(err)
	}
	if st.Forge != pinned {
		t.Fatalf("explicit configuration followed changed origin: %+v", st.Forge)
	}
	calls, _ := readListCalls(t, log)
	expected := []string{"original", "original", "original", "original", "changed", "changed", "changed", "changed", "pinned", "pinned", "pinned", "pinned"}
	if len(calls) != len(expected) {
		t.Fatalf("calls = %q, want four list calls per sync", calls)
	}
	for i, owner := range expected {
		if !strings.Contains(calls[i], "--repo github.com/"+owner+"/repo") {
			t.Errorf("sync history call %d = %q, want target %s", i, calls[i], owner)
		}
	}
}
