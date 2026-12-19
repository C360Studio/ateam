package state

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestForgeURLFromRemotePort(t *testing.T) {
	// Oracle: an ssh:// port is the SSH port and never reaches the API URL; an http(s) port is the web port (#291).
	t.Setenv("GITEA_URL", "")
	t.Setenv("ATEAM_FORGE", "")
	for _, tc := range []struct{ remote, wantBase string }{
		{"ssh://git@forge.example.test:2222/o/r.git", "https://forge.example.test"},
		{"ssh://git@gitea.example.test:2222/o/r.git", "https://gitea.example.test"},
		{"ssh://deploy@forge.example.test:2222/o/r.git", "https://forge.example.test"},
		{"SSH://git@forge.example.test:2222/o/r.git", "https://forge.example.test"},
		{"ssh://git@[fd00::1]:2222/o/r.git", "https://[fd00::1]"},
		{"ssh://git@forge.example.test/o/r.git", "https://forge.example.test"},
		{"git@forge.example.test:o/r.git", "https://forge.example.test"},
		{"https://forge.example.test:3000/o/r.git", "https://forge.example.test:3000"},
		{"http://forge.example.test:3000/o/r.git", "https://forge.example.test:3000"},
	} {
		t.Run(tc.remote, func(t *testing.T) {
			cfg := DetectForge(context.Background(), "", tc.remote)
			if cfg.Provider != ForgeGitea || cfg.BaseURL != tc.wantBase || cfg.Owner != "o" || cfg.Repo != "r" {
				t.Fatalf("DetectForge = %+v, want gitea %s o/r", cfg, tc.wantBase)
			}
		})
	}
	// GITEA_URL stays the way to name a web port an SSH remote cannot reveal.
	t.Setenv("GITEA_URL", "https://forge.example.test:8443")
	if cfg := DetectForge(context.Background(), "", "ssh://git@forge.example.test:2222/o/r.git"); cfg.BaseURL != "https://forge.example.test:8443" {
		t.Fatalf("GITEA_URL ignored: %+v", cfg)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestForgeGitHubAndGitea(t *testing.T) {
	host, owner, repo := ParseGitRemote("ssh://git@github.com/C360Studio/ateam.git")
	if host != "github.com" || owner != "C360Studio" || repo != "ateam" {
		t.Fatalf("ParseGitRemote SSH = (%q, %q, %q)", host, owner, repo)
	}

	host, owner, repo = ParseGitRemote("https://gitea.c360.local/c360/ateam.git")
	if host != "gitea.c360.local" || owner != "c360" || repo != "ateam" {
		t.Fatalf("ParseGitRemote HTTPS = (%q, %q, %q)", host, owner, repo)
	}

	var createdLabels []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/c360/ateam/issues":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"number":   10,
					"title":    "Support Gitea API v1",
					"state":    "open",
					"html_url": "http://gitea.local/c360/ateam/issues/10",
					"comments": 1,
					"labels":   []map[string]any{{"name": "status:needs-decision"}},
				},
				{
					"number":   12,
					"title":    "Zero comment Gitea issue",
					"state":    "open",
					"html_url": "http://gitea.local/c360/ateam/issues/12",
					"comments": 0,
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/c360/ateam/issues/10/comments":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"body": "Decision: use Gitea v1 issues and comments endpoints",
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/c360/ateam/pulls":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"number":   11,
					"title":    "Implement Gitea sync",
					"state":    "open",
					"draft":    true,
					"html_url": "http://gitea.local/c360/ateam/pulls/11",
					"head":     map[string]any{"ref": "codex/gitea-sync"},
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/repos/c360/ateam/labels":
			var body struct {
				Name string `json:"name"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			createdLabels = append(createdLabels, body.Name)
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cfg := ForgeConfig{
		Provider: ForgeGitea,
		BaseURL:  srv.URL,
		Owner:    "c360",
		Repo:     "ateam",
	}
	cards, err := SyncForgeBoard(context.Background(), t.TempDir(), cfg)
	if err != nil {
		t.Fatalf("SyncForgeBoard Gitea: %v", err)
	}
	if len(cards) != 3 {
		t.Fatalf("got %d cards, want 3", len(cards))
	}
	if cards[0].Column != "needs-decision" || cards[0].Forge != "gitea" || cards[0].Decision != "Decision: use Gitea v1 issues and comments endpoints" {
		t.Errorf("unexpected issue card: %+v", cards[0])
	}
	if cards[2].Column != "in-progress" || cards[2].Agent != "codex" {
		t.Errorf("unexpected PR card: %+v", cards[2])
	}

	labels, err := BootstrapForgeLabels(context.Background(), t.TempDir(), cfg)
	if err != nil {
		t.Fatalf("BootstrapForgeLabels Gitea: %v", err)
	}
	if len(labels) != len(StandardLabels) || len(createdLabels) != len(StandardLabels) {
		t.Errorf("bootstrapped %d labels, want %d", len(labels), len(StandardLabels))
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGitHubSyncPartialFailureAndLocalCardPreservation(t *testing.T) {
	binDir := t.TempDir()
	fakeGH := filepath.Join(binDir, "gh")

	// Probe 4a: Fake gh succeeds on issue list but fails on pr list -> SyncForgeBoard must return an error.
	scriptPartial := "#!/bin/sh\nif [ \"$1\" = \"issue\" ]; then\n  echo '[{\"number\":1,\"title\":\"Issue 1\",\"state\":\"OPEN\"}]'\n  exit 0\nfi\nexit 1\n"
	if err := os.WriteFile(fakeGH, []byte(scriptPartial), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	_, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub})
	if err == nil {
		t.Fatal("expected partial gh failure (issues ok, prs fail) to return an error, got nil")
	}

	// Probe 4b & G-06: When comments expansion fails/times out, SyncForgeBoard falls back to comment-free issue list and returns cards.
	// Closed lists answer [] as real gh does for open items, so #99 comes only from the comment-free open list,
	// whose CommentsUnread keeps GH-99's cached decision (#479).
	scriptFallback := "#!/bin/sh\ncase \"$*\" in\n  *comments*)\n    exit 1\n    ;;\n  *closed*)\n    echo '[]'\n    exit 0\n    ;;\nesac\nif [ \"$1\" = \"issue\" ]; then\n  echo '[{\"number\":99,\"title\":\"Remote Issue\",\"state\":\"OPEN\"}]'\n  exit 0\nfi\necho '[{\"number\":100,\"title\":\"Remote PR\",\"state\":\"OPEN\",\"isDraft\":true,\"headRefName\":\"claude/fix\"}]'\n"
	if err := os.WriteFile(fakeGH, []byte(scriptFallback), 0o755); err != nil {
		t.Fatal(err)
	}
	synced, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub})
	if err != nil {
		t.Fatalf("SyncForgeBoard fallback fake gh: %v", err)
	}
	st := &State{
		Cards: []BoardCard{
			{ID: "ATEAM-1", Number: 1, Title: "Universal CLI lifecycle hooks (Claude, Codex, Gemini) <5ms", Column: "done", Type: "epic", Agent: "gemini", Branch: "gemini/universal-hooks", Milestone: "v0.1 Foundation", Forge: "github"},
			{ID: "GH-404", Number: 404, Title: "Deleted GitHub issue", Column: "backlog", Forge: "github"},
			{ID: "GT-7", Number: 7, Title: "Gitea issue", Column: "in-progress", Forge: "gitea"},
			{ID: "GH-99", Number: 99, Title: "Remote Issue", Column: "backlog", Forge: "github", HoldReason: "Hold: waiting on schema", Decision: "Decision: keep hold"},
		},
	}
	uiCard, err := st.UpsertCard(BoardCard{Title: "Real dashboard task", Forge: "github", Column: "backlog", HoldReason: "Hold: dashboard hold"})
	if err != nil {
		t.Fatalf("UpsertCard: %v", err)
	}
	demoTitleTask, err := st.UpsertCard(BoardCard{Title: "Universal CLI lifecycle hooks (Claude, Codex, Gemini) <5ms", Column: "backlog", HoldReason: "Hold: user hold"})
	if err != nil {
		t.Fatalf("UpsertCard demoTitleTask: %v", err)
	}
	demoBranchTask, err := st.UpsertCard(BoardCard{Title: "Follow-up on universal hooks", Branch: "gemini/universal-hooks", Column: "in-progress"})
	if err != nil {
		t.Fatalf("UpsertCard demoBranchTask: %v", err)
	}
	cardSaveDir := t.TempDir()
	if err := Save(cardSaveDir, st); err != nil {
		t.Fatalf("Save: %v", err)
	}
	st, err = Load(cardSaveDir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	st.MergeForgeCards(synced, ForgeGitHub)
	if st.BoardSyncedAt.IsZero() {
		t.Fatal("expected BoardSyncedAt to be recorded after MergeForgeCards")
	}
	byID := make(map[string]BoardCard, len(st.Cards))
	for _, c := range st.Cards {
		byID[c.ID] = c
	}
	if _, ok := byID["ATEAM-1"]; ok {
		t.Fatalf("legacy demo card ATEAM-1 survived Load/MergeForgeCards: %+v", st.Cards)
	}
	if _, ok := byID["GH-404"]; ok {
		t.Fatalf("stale github card GH-404 survived MergeForgeCards: %+v", st.Cards)
	}
	if gotUI, ok := byID[uiCard.ID]; !ok || gotUI.HoldReason != "Hold: dashboard hold" {
		t.Fatalf("legitimate UpsertCard %s or its HoldReason was lost: %+v", uiCard.ID, st.Cards)
	}
	if gotTitle, ok := byID[demoTitleTask.ID]; !ok || gotTitle.HoldReason != "Hold: user hold" {
		t.Fatalf("legitimate UpsertCard with demo title %s was deleted: %+v", demoTitleTask.ID, st.Cards)
	}
	if gotBranch, ok := byID[demoBranchTask.ID]; !ok || gotBranch.Branch != "gemini/universal-hooks" {
		t.Fatalf("legitimate UpsertCard with demo branch %s was deleted: %+v", demoBranchTask.ID, st.Cards)
	}
	if _, ok := byID["GT-7"]; !ok {
		t.Fatalf("other-forge card GT-7 was deleted by GitHub sync: %+v", st.Cards)
	}
	if got99, ok := byID["GH-99"]; !ok || got99.HoldReason != "Hold: waiting on schema" || got99.Decision != "Decision: keep hold" {
		t.Fatalf("matching card GH-99 lost HoldReason or Decision: %+v", got99)
	}

	// Probe 4c (Review Finding #2): a comments attempt that never answers is cut off at its sub-timeout, and the
	// comment-free fallback and PR lists still succeed. The attempt gets at most ghCommentTimeout under the 30s parent
	// deadline, which keeps a slow start under load far inside the margin, while an unbounded attempt hangs until the
	// deadline and fails (#164).
	scriptSlowComments := "#!/bin/sh\ncase \"$*\" in\n  *comments*)\n    exec sleep 60\n    ;;\nesac\nif [ \"$1\" = \"issue\" ]; then\n  echo '[{\"number\":99,\"title\":\"Remote Issue\",\"state\":\"OPEN\"}]'\n  exit 0\nfi\necho '[{\"number\":100,\"title\":\"Remote PR\",\"state\":\"OPEN\",\"isDraft\":true,\"headRefName\":\"claude/fix\"}]'\n"
	if err := os.WriteFile(fakeGH, []byte(scriptSlowComments), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	slow, err := SyncForgeBoard(ctx, t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "c360", Repo: "ateam"})
	if err != nil {
		t.Fatalf("SyncForgeBoard with a comments attempt that never answers: %v", err)
	}
	if len(slow) != 2 {
		t.Fatalf("expected the comment-free fallback and PR lists to yield 2 cards, got %+v", slow)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestDualForgeSyncTimestampIsolation(t *testing.T) {
	binDir := t.TempDir()
	fakeGH := filepath.Join(binDir, "gh")
	writeFake(t, fakeGH, "if [ \"$1\" = \"issue\" ]; then\n  echo '[{\"number\":99,\"title\":\"Remote Issue\",\"state\":\"OPEN\"}]'\n  exit 0\nfi\necho '[{\"number\":100,\"title\":\"Remote PR\",\"state\":\"OPEN\",\"isDraft\":true,\"headRefName\":\"claude/fix\"}]'\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	dualRoot := t.TempDir()
	oldGHSync := time.Date(2026, 10, 19, 12, 0, 0, 0, time.UTC)
	if _, err := Update(dualRoot, func(cur *State) error {
		if err := cur.UpsertForge(ForgeConfig{Provider: ForgeGitHub, Owner: "c360", Repo: "ateam"}); err != nil {
			return err
		}
		cur.BoardSyncedAt = oldGHSync
		cur.Cards = []BoardCard{{ID: "GH-1", Number: 1, Title: "Stale GitHub card", Column: "backlog", Forge: "github"}}
		cur.MergeForgeCards([]BoardCard{{ID: "GT-1", Number: 1, Title: "Gitea item", Column: "backlog", Forge: "gitea"}}, ForgeGitea)
		return nil
	}); err != nil {
		t.Fatalf("Update dualRoot: %v", err)
	}
	afterGiteaMerge, err := Load(dualRoot)
	if err != nil {
		t.Fatalf("Load dualRoot: %v", err)
	}
	if !afterGiteaMerge.BoardSyncedAt.Equal(oldGHSync) {
		t.Fatalf("BoardSyncedAt after Gitea merge = %v, want %v", afterGiteaMerge.BoardSyncedAt, oldGHSync)
	}
	if snap, _ := afterGiteaMerge.BoardView(BoardQuery{}); snap.Forge != ForgeGitHub || snap.SyncedAt != oldGHSync.Format(time.RFC3339) {
		t.Fatalf("BoardView after Gitea merge reported (%s, %s), want (github, %s)", snap.Forge, snap.SyncedAt, oldGHSync.Format(time.RFC3339))
	}
	dualRefreshed, err := RefreshWithBestEffortSync(context.Background(), dualRoot, 30*time.Second)
	if err != nil {
		t.Fatalf("RefreshWithBestEffortSync dualRoot: %v", err)
	}
	if !dualRefreshed.SyncedAtFor(dualRefreshed.Forge).After(oldGHSync) {
		t.Fatalf("expected RefreshWithBestEffortSync to sync stale GitHub board despite recent Gitea merge, got %v", dualRefreshed.SyncedAtFor(dualRefreshed.Forge))
	}
	dualByID := make(map[string]BoardCard, len(dualRefreshed.Cards))
	for _, c := range dualRefreshed.Cards {
		dualByID[c.ID] = c
	}
	if _, ok := dualByID["GH-1"]; ok {
		t.Fatalf("stale GH-1 card survived RefreshWithBestEffortSync after Gitea merge: %+v", dualRefreshed.Cards)
	}
	if _, ok := dualByID["GH-99"]; !ok {
		t.Fatalf("expected fresh GH-99 card from GitHub sync, got: %+v", dualRefreshed.Cards)
	}
	if _, ok := dualByID["GT-1"]; !ok {
		t.Fatalf("expected Gitea card GT-1 to remain preserved, got: %+v", dualRefreshed.Cards)
	}
}

// Both forge fakes hold open PRs 1-60 and closed (merged) PRs 60-130, newest first. PR 60 is in both lists: it merged
// between the open and closed reads. Sorted by last update, PR 60 heads the closed list; sorted by creation it is last,
// outside the 50-item closed cap.
const fakeOpenPRs, fakeClosedLow, fakeClosedHigh = 60, 60, 130

// fakeClosedPRNumbers lists the closed PRs in the order a forge serves them.
func fakeClosedPRNumbers(byUpdate bool) []int {
	var nums []int
	if byUpdate {
		nums = append(nums, fakeClosedLow)
	}
	for n := fakeClosedHigh; n > fakeClosedLow; n-- {
		nums = append(nums, n)
	}
	if !byUpdate {
		nums = append(nums, fakeClosedLow)
	}
	return nums
}

// assertSyncedPRs merges synced into a fresh state and checks every open PR survived, wantClosed closed PRs were kept, and PR 60's closed copy won.
func assertSyncedPRs(t *testing.T, synced []BoardCard, provider ForgeProvider, wantClosed int) {
	t.Helper()
	prs := 0
	for _, c := range synced {
		if c.Type == "pr" {
			prs++
		}
	}
	// Open PRs 1-59 plus the most recently updated closed PRs (60, then 130 down).
	if want := fakeOpenPRs - 1 + wantClosed; prs != want {
		t.Fatalf("got %d PR cards, want %d", prs, want)
	}
	st := defaultState()
	st.Git.Branch = "main"
	st.Git.Worktrees = []Worktree{
		{Path: "/repo/.worktrees/old", Branch: "claude/pr-1", Head: "abc1234"},
		{Path: "/repo/.worktrees/merged", Branch: "claude/pr-60", Head: "def5678", AncestorOfMain: true},
	}
	st.MergeForgeCards(synced, provider)
	for i, want := range []string{"open PR #1", "merged via #60"} {
		if got := st.WorktreePRStatus(st.Git.Worktrees[i]); got != want {
			t.Fatalf("WorktreePRStatus(%s) = %q, want %q", st.Git.Worktrees[i].Branch, got, want)
		}
	}
}

// writeGitHubFake installs a fake gh that serves PR lists from files and honours --limit like gh does. Closed lists
// come back sorted by last update only when the call asks for it with --search sort:updated-desc. With rendezvous set,
// the open-issue attempt with comments fails at once, and each of the four comment-free list calls records that it
// started and then waits until all four have started before answering. The effective bound is ghList's 5s per-call
// timeout, which kills a call still alone (the fake's own ~10s give-up never fires). Calls made one after another
// therefore fail on their own, and four concurrent calls only need to start within 5s of each other (#164).
func writeGitHubFake(t *testing.T, rendezvous bool) {
	t.Helper()
	dir := t.TempDir()
	write := func(name string, nums []int, state string) {
		var lines []string
		for _, n := range nums {
			line := fmt.Sprintf(`{"number":%d,"title":"PR %d","state":"%s","headRefName":"claude/pr-%d"`, n, n, state, n)
			if state == "MERGED" {
				line += `,"mergedAt":"2026-10-24T00:00:00Z"`
			}
			lines = append(lines, line+"}")
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var open []int
	for n := fakeOpenPRs; n >= 1; n-- {
		open = append(open, n)
	}
	write("pr-open", open, "OPEN")
	write("pr-closed", fakeClosedPRNumbers(false), "MERGED")
	write("pr-closed-updated", fakeClosedPRNumbers(true), "MERGED")
	// argv: gh <kind> list --state <state> --limit <n> ...
	script := ""
	if rendezvous {
		started := filepath.Join(dir, "started")
		if err := os.Mkdir(started, 0o755); err != nil {
			t.Fatal(err)
		}
		script += "case \"$*\" in *comments*) exit 1;; esac\n" +
			"s='" + started + "'\n" +
			": > \"$s/$1-$4\"\n" +
			"i=0\n" +
			"while [ \"$(ls \"$s\" | wc -l)\" -lt 4 ]; do\n" +
			"  i=$((i+1)); [ \"$i\" -gt 200 ] && exit 1\n" +
			"  sleep 0.05\n" +
			"done\n"
	}
	script += "f='" + dir + "'/$1-$4\n" +
		"case \"$*\" in *sort:updated-desc*) f=\"$f-updated\";; esac\n" +
		"if [ ! -f \"$f\" ]; then echo '[]'; exit 0; fi\n" +
		"printf '['; head -n \"$6\" \"$f\" | paste -sd, -; printf ']'\n"
	writeFake(t, filepath.Join(dir, "gh"), script)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// writeFake writes an executable /bin/sh fake with body after the shebang and runs it once, outside any deadline, with
// ATEAM_FAKE_PREWARM set so it exits before doing anything. macOS checks a new executable on its first exec; under
// the full -race suite that check took up to 2.7s per file (#232, #233), enough to trip a sync deadline. Later execs
// of the same file skip it, so the test's timed calls measure the code under test.
func writeFake(t *testing.T, path, body string) {
	t.Helper()
	script := "#!/bin/sh\n[ -n \"$ATEAM_FAKE_PREWARM\" ] && exit 0\n" + body
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path)
	cmd.Env = append(os.Environ(), "ATEAM_FAKE_PREWARM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("prewarm %s: %v\n%s", path, err, out)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
// Scenario "Open work is never capped" (openspec/changes/forge-sync-cap-149) joins the main spec on archive.
func TestGitHubSyncNeverCapsOpenPRs(t *testing.T) {
	writeGitHubFake(t, false)
	synced, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub})
	if err != nil {
		t.Fatalf("SyncForgeBoard: %v", err)
	}
	assertSyncedPRs(t, synced, ForgeGitHub, closedItemCap)
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
// Scenario "Open work is never capped" (openspec/changes/forge-sync-cap-149) joins the main spec on archive.
func TestGitHubSyncRunsListsConcurrently(t *testing.T) {
	// The sync fits the 3s pickup budget because it costs the slowest list call, not the sum. The rendezvous fake proves
	// the four list calls are in flight together: each answers only once all four have started.
	writeGitHubFake(t, true)
	synced, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub})
	if err != nil {
		t.Fatalf("SyncForgeBoard with list calls that answer only once all four have started: %v", err)
	}
	assertSyncedPRs(t, synced, ForgeGitHub, closedItemCap)
}

// newGiteaFake serves open PRs 1-60, closed PRs 60-130, and open issues 1-55, newest first. A closed PR list is sorted
// by last update only when asked with sort=recentupdate. clamp > 0 caps the page size the way [api] MAX_RESPONSE_ITEMS
// does; ignorePage serves page 1 for every page.
func newGiteaFake(t *testing.T, clamp int, ignorePage bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		isPR := strings.HasSuffix(r.URL.Path, "/pulls")
		var nums []int
		switch {
		case isPR && q.Get("state") == "open":
			for n := fakeOpenPRs; n >= 1; n-- {
				nums = append(nums, n)
			}
		case isPR && q.Get("state") == "closed":
			nums = fakeClosedPRNumbers(q.Get("sort") == "recentupdate")
		case !isPR && q.Get("type") == "issues" && q.Get("state") == "open":
			for n := 55; n >= 1; n-- {
				nums = append(nums, n)
			}
		}
		limit, _ := strconv.Atoi(q.Get("limit"))
		if limit < 1 {
			limit = 50
		}
		if clamp > 0 && limit > clamp {
			limit = clamp
		}
		page, _ := strconv.Atoi(q.Get("page"))
		if page < 1 || ignorePage {
			page = 1
		}
		items := []map[string]any{}
		for i := (page - 1) * limit; i < len(nums) && i < page*limit; i++ {
			n := nums[i]
			item := map[string]any{"number": n, "title": fmt.Sprintf("item %d", n), "state": q.Get("state")}
			if isPR {
				item["head"] = map[string]any{"ref": fmt.Sprintf("claude/pr-%d", n)}
				item["merged"] = q.Get("state") == "closed"
			}
			items = append(items, item)
		}
		_ = json.NewEncoder(w).Encode(items)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
// Scenario "Open work is never capped" (openspec/changes/forge-sync-cap-149) joins the main spec on archive.
func TestGiteaSyncNeverCapsOpenPRs(t *testing.T) {
	for _, tc := range []struct {
		name       string
		clamp      int
		wantClosed int
	}{
		{name: "server honours limit", clamp: 0, wantClosed: closedItemCap},
		// The clamp also shortens the single closed page; open work must still page through all 60.
		{name: "server clamps page size to 30", clamp: 30, wantClosed: 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := newGiteaFake(t, tc.clamp, false)
			synced, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "c360", Repo: "ateam"})
			if err != nil {
				t.Fatalf("SyncForgeBoard: %v", err)
			}
			issues := 0
			for _, c := range synced {
				if c.Type == "issue" {
					issues++
				}
			}
			if issues != 55 {
				t.Fatalf("got %d issue cards, want 55", issues)
			}
			assertSyncedPRs(t, synced, ForgeGitea, tc.wantClosed)
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
// Scenario "Open work is never capped" (openspec/changes/forge-sync-cap-149) joins the main spec on archive.
func TestGiteaSyncStopsWhenServerIgnoresPage(t *testing.T) {
	srv := newGiteaFake(t, 0, true)
	// Without the no-new-numbers stop the paging loop only ends when this deadline kills it.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	synced, err := SyncForgeBoard(ctx, t.TempDir(), ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "c360", Repo: "ateam"})
	if err != nil {
		t.Fatalf("SyncForgeBoard: %v", err)
	}
	if len(synced) == 0 {
		t.Fatal("got no cards, want page 1 of each list")
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGitHubCommentBudgetIsHalfTheParentDeadline(t *testing.T) {
	// Each open PR's comments call keeps half the deadline, at most 5s (#778 changed only the open-issues call).
	if got := ghCommentBudget(context.Background()); got != ghCommentTimeout {
		t.Fatalf("budget with no deadline = %v, want ghCommentTimeout %v", got, ghCommentTimeout)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if got := ghCommentBudget(ctx); got < 1400*time.Millisecond || got > 1500*time.Millisecond {
		t.Fatalf("budget under a 3s deadline = %v, want about 1.5s", got)
	}
	long, cancelLong := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelLong()
	if got := ghCommentBudget(long); got != 5*time.Second {
		t.Fatalf("budget under a 20s deadline = %v, want the 5s cap", got)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGitHubIssueCommentBudgetIsTwoThirdsOfTheParentDeadline(t *testing.T) {
	if got := ghIssueCommentBudget(context.Background()); got != 10*time.Second {
		t.Fatalf("budget with no deadline = %v, want 10s", got)
	}
	// The best-effort refresh syncs each forge under 10s: 2/3 of 10s is 6.67s, enough for semengine's 5.9s call (#778).
	refresh, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if got := ghIssueCommentBudget(refresh); got < 6500*time.Millisecond || got > 6667*time.Millisecond {
		t.Fatalf("budget under a 10s deadline = %v, want about 6.67s", got)
	}
	// ateam state sync runs under 20s: 2/3 is 13.3s, capped at 10s so a hung call still falls back.
	sync, cancelSync := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelSync()
	if got := ghIssueCommentBudget(sync); got != 10*time.Second {
		t.Fatalf("budget under a 20s deadline = %v, want the 10s cap", got)
	}
}

// ghSixSecondComments answers the open-issues-with-comments call after 6s, the slowest call measured on semengine
// rounded up (#778), with a Depends on: line found only in a comment; the comment-free list lacks it.
const ghSixSecondComments = `case "$*" in
*"issue list --state open"*comments*) sleep 6; printf '[{"number":2,"title":"two","state":"OPEN","body":"","comments":[{"body":"Depends on: #1"}]}]'; exit 0;;
*"issue list --state open"*) printf '[{"number":2,"title":"two","state":"OPEN","body":""}]'; exit 0;;
esac
printf '[]'
`

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGitHubSyncReadsA6sCommentsCallUnderTheSyncDeadline(t *testing.T) {
	// ateam state sync's 20s deadline (cmd/ateam/main.go): the 5s cap before #778 dropped this call to the fallback.
	installForgeCLI(t, "gh", ghSixSecondComments)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cards, err := SyncForgeBoard(ctx, t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].CommentsUnread || !reflect.DeepEqual(cards[0].DependsOn, []int{1}) {
		t.Fatalf("cards = %+v, want issue #2 read with DependsOn [1]", cards)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestBestEffortRefreshReadsA6sCommentsCall(t *testing.T) {
	// pickup, next and queue-check refresh a stale cache under 10s per forge; the comments call gets about 6.7s (#778).
	installForgeCLI(t, "gh", ghSixSecondComments)
	root := t.TempDir()
	if _, err := Update(root, func(cur *State) error {
		return cur.UpsertForge(ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"})
	}); err != nil {
		t.Fatal(err)
	}
	st, err := RefreshWithBestEffortSync(context.Background(), root, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	var got *BoardCard
	for i := range st.Cards {
		if st.Cards[i].Number == 2 && st.Cards[i].Forge == string(ForgeGitHub) {
			got = &st.Cards[i]
		}
	}
	if got == nil || got.CommentsUnread || !reflect.DeepEqual(got.DependsOn, []int{1}) {
		t.Fatalf("card = %+v (sync error %q), want issue #2 read with DependsOn [1]", got, st.BoardSyncError)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGitHubSyncFallsBackFromAHungCommentsCallInsideTheRefreshDeadline(t *testing.T) {
	// A comments call that never answers must leave the comment-free fallback time inside the 10s per-forge deadline.
	installForgeCLI(t, "gh", `case "$*" in
*"issue list --state open"*comments*) exec sleep 60;;
*"issue list --state open"*) printf '[{"number":2,"title":"two","state":"OPEN","body":""}]'; exit 0;;
esac
printf '[]'
`)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cards, err := SyncForgeBoard(ctx, t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"})
	if err != nil {
		t.Fatalf("SyncForgeBoard with a hung comments call: %v", err)
	}
	if len(cards) != 1 || !cards[0].CommentsUnread {
		t.Fatalf("cards = %+v, want issue #2 from the fallback, marked comments-unread", cards)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGitHubSyncGivesSlowCommentsTheDeadlineBudget(t *testing.T) {
	// A comments call slower than the old fixed 750ms cap (a real repository takes about 0.8s) must land rather than
	// fall back without comment bodies (#162). The call takes 1s against a 10s budget, so load cannot flip the result;
	// TestGitHubIssueCommentBudgetIsTwoThirdsOfTheParentDeadline owns the budget arithmetic.
	saved := ghIssueCommentTimeout
	ghIssueCommentTimeout = 10 * time.Second
	t.Cleanup(func() { ghIssueCommentTimeout = saved })
	installForgeCLI(t, "gh", "case \"$*\" in *comments*) sleep 1; printf '[{\"number\":7,\"title\":\"Pick a store\",\"state\":\"OPEN\",\"comments\":[{\"body\":\"Decision: X\"}]}]'; exit 0;; esac\nprintf '[]'\n")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cards, err := SyncForgeBoard(ctx, t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "chosen", Repo: "target"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].Decision != "Decision: X" {
		t.Fatalf("cards = %+v, want issue #7 with Decision from its slow comments call", cards)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestGiteaSyncFetchesCommentsConcurrentlyWithinLimit(t *testing.T) {
	const issues = 20
	var (
		mu       sync.Mutex
		inFlight int
		peak     int
		released = make(chan struct{})
		release  sync.Once
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var items []map[string]any
		switch {
		case strings.HasSuffix(r.URL.Path, "/comments"):
			// Hold every fetch until the limit is in flight, then give an unbounded caller a moment to exceed it before
			// letting every fetch through. Fetches made one at a time never reach the limit and are let through by the
			// 1s timer instead, inside fetchGiteaIssueComments' 1.5s timeout.
			mu.Lock()
			inFlight++
			peak = max(peak, inFlight)
			switch {
			case inFlight > giteaCommentFetchLimit:
				release.Do(func() { close(released) })
			case inFlight == giteaCommentFetchLimit:
				time.AfterFunc(250*time.Millisecond, func() { release.Do(func() { close(released) }) })
			}
			mu.Unlock()
			select {
			case <-released:
			case <-time.After(time.Second):
				release.Do(func() { close(released) })
			}
			mu.Lock()
			inFlight--
			mu.Unlock()
			n := path.Base(path.Dir(r.URL.Path))
			_ = json.NewEncoder(w).Encode([]map[string]any{{"body": "Decision: issue " + n}})
			return
		case q.Get("type") == "issues" && q.Get("state") == "open" && q.Get("page") == "1":
			for n := issues; n >= 1; n-- {
				items = append(items, map[string]any{"number": n, "title": fmt.Sprintf("issue %d", n), "state": "open", "comments": 1})
			}
		}
		if items == nil {
			items = []map[string]any{}
		}
		_ = json.NewEncoder(w).Encode(items)
	}))
	t.Cleanup(srv.Close)

	cards, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "c360", Repo: "ateam"})
	if err != nil {
		t.Fatalf("SyncForgeBoard: %v", err)
	}
	mu.Lock()
	gotPeak := peak
	mu.Unlock()
	if gotPeak != giteaCommentFetchLimit {
		t.Fatalf("peak concurrent comment fetches = %d, want exactly the limit %d", gotPeak, giteaCommentFetchLimit)
	}
	if len(cards) != issues {
		t.Fatalf("got %d cards, want %d", len(cards), issues)
	}
	for _, c := range cards {
		if want := fmt.Sprintf("Decision: issue %d", c.Number); c.Decision != want {
			t.Errorf("card #%d Decision = %q, want %q", c.Number, c.Decision, want)
		}
	}
}

// Each want is the input line itself or "", written by hand from the Recorded decision lines Requirement (#421).
// spec: harness / Recorded decision lines
func TestFindDecisionLineGrammar(t *testing.T) {
	cases := []struct{ text, want string }{
		{"Decision: use Gitea v1 issues", "Decision: use Gitea v1 issues"},
		{"ruling: keep it", "ruling: keep it"},
		{"__Decision:__ ship it", "__Decision:__ ship it"},
		{"**Owner ruling (2026-10-30):** keep the cap", "**Owner ruling (2026-10-30):** keep the cap"},
		{"Owner decision 2026-11-26: placed in v0.4.7", "Owner decision 2026-11-26: placed in v0.4.7"},
		{"Owner rulings on #415's open questions (2026-11-27, via Enjoy):", "Owner rulings on #415's open questions (2026-11-27, via Enjoy):"},
		{"  OWNER DECISION, 2026-10-22: stop the run", "OWNER DECISION, 2026-10-22: stop the run"},
		{"Owner decision needed: pick A or B", ""},
		{"Owner decision on #240: file the flake first", ""},
		{"> Owner ruling (2026-10-30): quoted", ""},
		{"The owner decision 2026-11-26 was to wait", ""},
		{"Decision pending 2026-11-26", ""},
		{"Owner decision due 20261126", ""},
		{"intro\r\nOwner decision needed: x\n**Ruling:** y", "**Ruling:** y"},
	}
	for _, tc := range cases {
		got := ""
		if lines := decisionLines(tc.text); len(lines) > 0 {
			got = lines[0]
		}
		if got != tc.want {
			t.Errorf("first decisionLines(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

// spec: harness / Recorded decision lines
func TestRecordedDecisionFeedsQueueCheck(t *testing.T) {
	const desc = "Order: #1"
	ms := &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", OpenIssues: 1}}}
	undated := forgeIssuePayload{Body: "Owner decision needed: pick A or B"}
	dated := forgeIssuePayload{Body: undated.Body, CommentBodies: []string{"Owner decision needed: pick A or B", "**Owner ruling (2026-10-30):** keep the cap"}}

	card := issue(1, "A", desc, withLabels("status:needs-decision"))
	card.Decision = extractDecisionSummary(undated, card.Labels, card.Milestone)
	if got := computeQueue([]BoardCard{card}, "github", ms, DefaultQueueMaxMilestoneIssues); len(got.Findings) != 0 {
		t.Fatalf("undated owner question: findings = %+v, want none", got.Findings)
	}

	card.Decision = extractDecisionSummary(dated, card.Labels, card.Milestone)
	want := []QueueFinding{{Rule: "Q3", Issue: 1, Message: "status:needs-decision, but a decision is recorded: **Owner ruling (2026-10-30):** keep the cap"}}
	if got := computeQueue([]BoardCard{card}, "github", ms, DefaultQueueMaxMilestoneIssues); !reflect.DeepEqual(got.Findings, want) {
		t.Fatalf("dated owner ruling: findings = %+v, want %+v", got.Findings, want)
	}
}

// Fixtures copied verbatim from the forge on 2026-12-07 (#678): #508's and #476's owner placement notes, #476's
// earlier note, and #477's placement-only comment, which never matched the decision grammar.
const (
	placement508 = "Owner decision 2026-12-03 (recorded by claude on the owner's approval): placed in v0.4.17 Cleanup. The former v0.4.14 Whole-review follow-ups was split into four milestones so gate defects land first; this one holds cleanup and low-harm defects."
	note476      = "Note (recorded by claude, 2026-12-02): #565 removes `internal/bench` and is ordered before this issue in v0.4.14. Drop the `internal/bench` items when you pick this up."
	placement477 = "Milestone placement only, 2026-12-03, by claude on the owner's approval: moved to v0.4.17 Cleanup when the former v0.4.14 Whole-review follow-ups was split into four milestones. The decision this issue asks for is still open."
	sameLineRule = "Owner decision 2026-12-07: placed in v0.4.17 Cleanup. Ruling: keep the cap."
	cleanup      = "v0.4.17 Cleanup"
	// prefix779 is the prepare skill's step 5 prefix as #779's reproduction table quotes it.
	prefix779 = "Owner decision 2026-12-10 (recorded by claude on the owner's approval): "
)

// Each want is written by hand from the Recorded decision lines Requirement as #678 changes it: is the line a
// placement record for the milestone, and where does an explicit Decision:/Ruling: marker start (-1 for none).
// spec: harness / Recorded decision lines
func TestPlacementRecord(t *testing.T) {
	cases := []struct {
		line, milestone string
		placement       bool
		marker          int
	}{
		{placement508, cleanup, true, -1},
		{"Owner ruling (2026-11-27): placed on v0.4.7 at the front of its order (#427 -> #429 -> #402).", "v0.4.7 Review loop follow-ups", true, -1},
		{"**Owner decision 2026-11-24:** Scheduled in milestone v0.4.5 Adopter quality lessons.", "v0.4.5 Adopter quality lessons", true, -1},
		{"Owner decision 2026-11-30: placed at the front of v0.4.12, #522 then #523.", "v0.4.12 Gate follow-ups", true, -1},
		{sameLineRule, cleanup, true, 54},
		{"Owner decision 2026-12-07: placed in v0.4.17 Cleanup. **decision:** ship it", cleanup, true, 56},
		{placement508, "v0.4.18 Coordinator and hosts", false, -1},
		{"Owner decision 2026-12-07: placed in v0.4.170 Later.", cleanup, false, -1},
		{"Ruling: placed on hold until the gate lands", cleanup, false, -1},
		{"Ruling: placed on hold until v0.4.17 gate fixes land.", cleanup, true, -1},
		{"**Decision:** placed in v0.4.17 Cleanup", cleanup, true, -1},
		{"Decision: use Gitea v1 issues", cleanup, false, -1},
		{placement508, "", false, -1},
		{"resolved -> backlog", cleanup, false, -1},
		// #779: a word keeps its inner hyphens, so a pre-release title matches whole and only whole.
		{prefix779 + "placed in v0.1.0-alpha.19, position 2 of 7.", "v0.1.0-alpha.19", true, -1},
		{prefix779 + "placed in `v0.1.0-beta.2`.", "v0.1.0-beta.2", true, -1},
		{prefix779 + "placed in v0.1.0-alpha.19, position 2 of 7.", "v0.1.0-alpha.1", false, -1},
		{prefix779 + "placed in pilot-run.", "pilot", false, -1},
		{prefix779 + "placed in later.", "later", true, -1},
		{prefix779 + "placed in v0.1.0-alpha.19- the next pre-release.", "v0.1.0-alpha.19", true, -1},
		// #779 review round 1: only the text after the first colon names the milestone, and an empty trimmed word
		// never matches.
		{"Owner decision 2026-12-11: placed on hold until legal signs off.", "2026-12-11 Release", false, -1},
		{"Owner decision 2026-12-11: placed in 2026-12-11 Release.", "2026-12-11 Release", true, -1},
		{"Ruling: placed on hold pending `legal`.", "- Triage", false, -1},
		{prefix779 + "placed in - Triage.", "- Triage", true, -1},
		{prefix779 + "moved from `backlog` to the milestone `v0.1.0-alpha.19`, position 2 of 7.", "v0.1.0-alpha.19", false, -1},
	}
	for _, tc := range cases {
		placement, marker := placementRecord(tc.line, tc.milestone)
		if placement != tc.placement || marker != tc.marker {
			t.Errorf("placementRecord(%q, %q) = (%v, %d), want (%v, %d)", tc.line, tc.milestone, placement, marker, tc.placement, tc.marker)
		}
	}
}

// spec: harness / Recorded decision lines
func TestExtractDecisionPlacement(t *testing.T) {
	// A placement line whose Ruling: starts past the 120-character cut: stored whole (amended D3), so the cut, which
	// happens only at display and after the marker, cannot drop it.
	longRule := "Owner decision 2026-12-07 (recorded by claude on the owner's approval): placed in v0.4.17 Cleanup after the gate work lands. Ruling: keep the cap."
	if i := strings.Index(longRule, "Ruling:"); i <= 120 {
		t.Fatalf("fixture marker at %d, want past the 120-character cut", i)
	}
	cases := []struct {
		name     string
		comments []string // oldest first
		want     string
	}{
		{"#508 placement alone", []string{placement508}, placement508},
		{"#476 note then placement", []string{note476, placement508}, placement508},
		{"#477 placement-only note", []string{placement477}, ""},
		{"placement newer than a ruling", []string{"Ruling: keep the cap", placement508}, "Ruling: keep the cap"},
		{"ruling on a later line of the placement comment", []string{placement508 + "\nRuling: keep the cap"}, "Ruling: keep the cap"},
		{"ruling on the placement line", []string{sameLineRule}, sameLineRule},
		{"ruling past the cut", []string{longRule}, longRule},
	}
	for _, tc := range cases {
		it := forgeIssuePayload{CommentBodies: tc.comments}
		if got := extractDecisionSummary(it, nil, cleanup); got != tc.want {
			t.Errorf("%s: decision = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// #779's reproduction table, each row with its own milestone: the control and rows 2-3 as written, rows 4-5 as the
// prepare skill now emits them, and the historical "moved from" wording of row 4, which keeps its Q3 finding.
// spec: harness / Recorded decision lines
func TestPrepareNotesDoNotResolveQ3(t *testing.T) {
	moved := prefix779 + "moved from `backlog` to the milestone `v0.1.0-alpha.19` (...), position 2 of 7."
	cases := []struct {
		name, comment, milestone string
		q3                       bool
	}{
		{"control", prefix779 + "placed in v0.4.17, position 2 of 7.", cleanup, false},
		{"row 2", prefix779 + "placed in v0.1.0-alpha.19, position 2 of 7.", "v0.1.0-alpha.19", false},
		{"row 3", prefix779 + "placed in `v0.1.0-beta.2`.", "v0.1.0-beta.2", false},
		{"row 4 as prepare emits it", prefix779 + "placed in v0.1.0-alpha.19, position 2 of 7.", "v0.1.0-alpha.19", false},
		{"row 5 as prepare emits it", prefix779 + "placed in later.", "later", false},
		{"row 4 historical wording", moved, "v0.1.0-alpha.19", true},
		{"date in the header only", "Owner decision 2026-12-11: placed on hold until legal signs off.", "2026-12-11 Release", true},
		{"date named after the colon", "Owner decision 2026-12-11: placed in 2026-12-11 Release.", "2026-12-11 Release", false},
		{"punctuation-only milestone word, unrelated ruling", "Ruling: placed on hold pending `legal`.", "- Triage", true},
		{"punctuation-only milestone word, placed", prefix779 + "placed in - Triage.", "- Triage", false},
	}
	for _, tc := range cases {
		ms := &MilestoneSnapshot{Items: []MilestoneCount{{Title: tc.milestone, OpenIssues: 1}}}
		card := issue(1, tc.milestone, "Order: #1", withLabels("status:needs-decision"))
		card.Decision = extractDecisionSummary(forgeIssuePayload{CommentBodies: []string{tc.comment}}, card.Labels, card.Milestone)
		var want []QueueFinding
		if tc.q3 {
			want = []QueueFinding{{Rule: "Q3", Issue: 1, Message: "status:needs-decision, but a decision is recorded: " + cutDecision(tc.comment)}}
		}
		if got := computeQueue([]BoardCard{card}, "github", ms, DefaultQueueMaxMilestoneIssues); !reflect.DeepEqual(got.Findings, want) {
			t.Errorf("%s: findings = %+v, want %+v", tc.name, got.Findings, want)
		}
	}
}

// spec: harness / Recorded decision lines
func TestPlacementDoesNotResolveQ3(t *testing.T) {
	ms := &MilestoneSnapshot{Items: []MilestoneCount{{Title: cleanup, OpenIssues: 1}}}
	cases := []struct {
		name     string
		comments []string
		want     string // the Q3 message's decision, "" for no finding
	}{
		{"#508", []string{placement508}, ""},
		{"#476", []string{note476, placement508}, ""},
		{"#477", []string{placement477}, ""},
		{"same-line ruling", []string{sameLineRule}, "Ruling: keep the cap."},
		{"older ruling", []string{"Ruling: keep the cap", placement508}, "Ruling: keep the cap"},
	}
	for _, tc := range cases {
		card := issue(1, cleanup, "Order: #1", withLabels("status:needs-decision"))
		card.Decision = extractDecisionSummary(forgeIssuePayload{CommentBodies: tc.comments}, card.Labels, card.Milestone)
		var want []QueueFinding
		if tc.want != "" {
			want = []QueueFinding{{Rule: "Q3", Issue: 1, Message: "status:needs-decision, but a decision is recorded: " + tc.want}}
		}
		if got := computeQueue([]BoardCard{card}, "github", ms, DefaultQueueMaxMilestoneIssues); !reflect.DeepEqual(got.Findings, want) {
			t.Errorf("%s: findings = %+v, want %+v", tc.name, got.Findings, want)
		}
	}

	// The placement stays a recorded decision for the session summary.
	card := issue(508, cleanup, "Order: #508")
	card.Decision = extractDecisionSummary(forgeIssuePayload{CommentBodies: []string{placement508}}, nil, card.Milestone)
	st := &State{Cards: []BoardCard{card}}
	if got := BuildPickupSummary(st); !strings.Contains(got, "Recent decisions:\n  - GH-508 (issue 508): "+placement508[:120]+"\n") {
		t.Errorf("summary does not list #508's placement:\n%s", got)
	}
}

// The 120-character display cut must not change whether a placement resolves Q3 (#678 review round 1). The first two
// lines are the reviewer's literal reproductions; the padded ones put the cut before the colon, inside the verb,
// inside the milestone token and just before it, and each asserts where its anchor sits so the boundary is reached.
// spec: harness / Recorded decision lines
func TestPlacementSurvivesDisplayCut(t *testing.T) {
	padded := func(n int) string {
		return "Owner decision 2026-12-07 (" + strings.Repeat("a", n) + "): placed in v0.4.17 Cleanup."
	}
	cases := []struct {
		name, line, anchor string
		start              int // where anchor must start; -1 skips the check
	}{
		{"review repro 1", "Owner decision 2026-12-07 (recorded by claude on the owner's approval after the coordinator confirmed the milestone order): placed in v0.4.17 Cleanup.", "", -1},
		{"review repro 2", "Owner decision 2026-12-07: placed at the front after the gate fixes, review fixes, and documentation fixes all land in v0.4.17 Cleanup.", "", -1},
		{"cut before the colon", padded(100), "):", 127},
		{"cut inside the verb", padded(87), "placed", 117},
		{"cut inside the milestone", padded(77), "v0.4.17", 117},
		{"cut just before the milestone", padded(81), "v0.4.17", 121},
	}
	ms := &MilestoneSnapshot{Items: []MilestoneCount{{Title: cleanup, OpenIssues: 1}}}
	for _, tc := range cases {
		if tc.start >= 0 && strings.Index(tc.line, tc.anchor) != tc.start {
			t.Fatalf("%s: %q starts at %d, want %d", tc.name, tc.anchor, strings.Index(tc.line, tc.anchor), tc.start)
		}
		if len(tc.line) <= 120 {
			t.Fatalf("%s: line is %d characters, want past the cut", tc.name, len(tc.line))
		}
		card := issue(1, cleanup, "Order: #1", withLabels("status:needs-decision"))
		card.Decision = extractDecisionSummary(forgeIssuePayload{CommentBodies: []string{tc.line}}, card.Labels, card.Milestone)
		if card.Decision != tc.line {
			t.Errorf("%s: decision = %q, want the whole line", tc.name, card.Decision)
		}
		if got := computeQueue([]BoardCard{card}, "github", ms, DefaultQueueMaxMilestoneIssues); len(got.Findings) != 0 {
			t.Errorf("%s: findings = %+v, want none", tc.name, got.Findings)
		}
		st := &State{Cards: []BoardCard{card}}
		if got := BuildPickupSummary(st); !strings.Contains(got, ": "+tc.line[:120]+"\n") {
			t.Errorf("%s: summary does not list the line cut to 120 characters:\n%s", tc.name, got)
		}
	}
}

// The whole placement reaches Q3 through every source and the cache merge (#678 review round 1): GitHub's JSON
// comment list, the issue body, and a sync that could not read the comments, which keeps the cached decision.
// spec: harness / Recorded decision lines
func TestPlacementWholeAcrossSources(t *testing.T) {
	long := "Owner decision 2026-12-07 (recorded by claude on the owner's approval after the coordinator confirmed the milestone order): placed in v0.4.17 Cleanup."
	raw, err := json.Marshal([]struct {
		Body string `json:"body"`
	}{{Body: long}})
	if err != nil {
		t.Fatal(err)
	}
	ms := &MilestoneSnapshot{Items: []MilestoneCount{{Title: cleanup, OpenIssues: 1}}}
	for name, it := range map[string]forgeIssuePayload{
		"github comments": {Comments: raw},
		"issue body":      {Body: long},
	} {
		if got := extractDecisionSummary(it, nil, cleanup); got != long {
			t.Errorf("%s: decision = %q, want the whole line", name, got)
		}
	}

	existing := issue(1, cleanup, "Order: #1", withLabels("status:needs-decision"))
	existing.Column, existing.Decision = "needs-decision", long
	updated := existing
	updated.Decision, updated.CommentsUnread = "", true
	merged := updated
	merged.Decision = mergedDecision(existing, updated)
	if merged.Decision != long {
		t.Fatalf("merged decision = %q, want the cached whole line", merged.Decision)
	}
	if got := computeQueue([]BoardCard{merged}, "github", ms, DefaultQueueMaxMilestoneIssues); len(got.Findings) != 0 {
		t.Errorf("merged card: findings = %+v, want none", got.Findings)
	}
}

// A cut can create a milestone token as well as drop one (#678 review round 2): cutting "v0.4.170" after "v0.4.17"
// turns a line D2 does not count as a placement into one. Every decision is stored whole, so Q3 judges the full
// line; only the Q3 message and the summary cut. The last case is a marker whose own text reads like a placement
// note: the combined line is stored whole and is a ruling (amended D3), so Q3 reports it and shows it from its marker.
// spec: harness / Recorded decision lines
func TestDecisionClassifiedWhole(t *testing.T) {
	wrongMilestone := "Owner decision 2026-12-07 (" + strings.Repeat("a", 73) + "): placed in v0.4.170 Later."
	if i := strings.Index(wrongMilestone, "v0.4.170"); i != 113 {
		t.Fatalf("v0.4.170 starts at %d, want 113 so the cut at 120 leaves v0.4.17", i)
	}
	if !strings.HasSuffix(wrongMilestone[:120], "placed in v0.4.17") {
		t.Fatalf("cut = %q, want it to end in the milestone token", wrongMilestone[:120])
	}
	nested := "Owner decision 2026-12-07: placed in v0.4.17 Cleanup. Ruling: placed in v0.4.17 Cleanup."
	ms := &MilestoneSnapshot{Items: []MilestoneCount{{Title: cleanup, OpenIssues: 1}}}
	cases := []struct {
		name, line, decision, shown string
	}{
		{"wrong milestone cut into the current one", wrongMilestone, wrongMilestone, wrongMilestone[:120]},
		{"marker whose text is a placement", nested, nested, "Ruling: placed in v0.4.17 Cleanup."},
	}
	for _, tc := range cases {
		card := issue(1, cleanup, "Order: #1", withLabels("status:needs-decision"))
		card.Decision = extractDecisionSummary(forgeIssuePayload{CommentBodies: []string{tc.line}}, card.Labels, card.Milestone)
		if card.Decision != tc.decision {
			t.Errorf("%s: decision = %q, want %q", tc.name, card.Decision, tc.decision)
		}
		want := []QueueFinding{{Rule: "Q3", Issue: 1, Message: "status:needs-decision, but a decision is recorded: " + tc.shown}}
		if got := computeQueue([]BoardCard{card}, "github", ms, DefaultQueueMaxMilestoneIssues); !reflect.DeepEqual(got.Findings, want) {
			t.Errorf("%s: findings = %+v, want %+v", tc.name, got.Findings, want)
		}
	}
}

// Amended D3 (#678 review rounds 3 and 4; rulings https://github.com/C360Studio/ateam/pull/699#issuecomment-7487643013,
// https://github.com/C360Studio/ateam/pull/699#issuecomment-7488003507, approved at sha256:c75b0f281266). S is the
// judge's standalone line and C the combined one that carries it: S alone is a placement under D2 and gives no Q3
// finding; C is stored whole, is a ruling, wins over an older proceed instruction and is shown from its marker. Both
// marker spellings, every comment source. Expected stored and displayed values are literals.
// spec: harness / Recorded decision lines
func TestExplicitMarkerStaysRuling(t *testing.T) {
	ms := &MilestoneSnapshot{Items: []MilestoneCount{{Title: cleanup, OpenIssues: 1}}}
	jsonComments := func(bodies ...string) json.RawMessage {
		list := make([]struct {
			Body string `json:"body"`
		}, len(bodies))
		for i, b := range bodies {
			list[i].Body = b
		}
		raw, err := json.Marshal(list)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	const proceed = "Ruling: proceed with the work"
	for _, spelling := range []string{"Ruling:", "Decision:"} {
		standalone := spelling + " placed on hold until v0.4.17 gate fixes land."
		combined := "Owner decision 2026-12-07: placed in v0.4.17 Cleanup. " + standalone
		cases := []struct {
			name     string
			it       forgeIssuePayload
			decision string
			q3       bool
		}{
			{"S gitea comments", forgeIssuePayload{CommentBodies: []string{standalone}}, standalone, false},
			{"S github comments", forgeIssuePayload{Comments: jsonComments(standalone)}, standalone, false},
			{"S issue body", forgeIssuePayload{Body: standalone}, standalone, false},
			{"C gitea comments", forgeIssuePayload{CommentBodies: []string{combined}}, combined, true},
			{"C gitea comments, older proceed", forgeIssuePayload{CommentBodies: []string{proceed, combined}}, combined, true},
			{"C github comments", forgeIssuePayload{Comments: jsonComments(combined)}, combined, true},
			{"C github comments, older proceed", forgeIssuePayload{Comments: jsonComments(proceed, combined)}, combined, true},
			{"C issue body", forgeIssuePayload{Body: combined}, combined, true},
			{"body proceed, newer C comment", forgeIssuePayload{Body: proceed, CommentBodies: []string{combined}}, combined, true},
			{"S newer than an older proceed", forgeIssuePayload{CommentBodies: []string{proceed, standalone}}, proceed, true},
		}
		for _, tc := range cases {
			name := spelling + " " + tc.name
			card := issue(1, cleanup, "Order: #1", withLabels("status:needs-decision"))
			card.Decision = extractDecisionSummary(tc.it, card.Labels, card.Milestone)
			if card.Decision != tc.decision {
				t.Errorf("%s: decision = %q, want %q", name, card.Decision, tc.decision)
			}
			shown := tc.decision
			if tc.decision == combined {
				shown = standalone
			}
			var want []QueueFinding
			if tc.q3 {
				want = []QueueFinding{{Rule: "Q3", Issue: 1, Message: "status:needs-decision, but a decision is recorded: " + shown}}
			}
			if got := computeQueue([]BoardCard{card}, "github", ms, DefaultQueueMaxMilestoneIssues); !reflect.DeepEqual(got.Findings, want) {
				t.Errorf("%s: findings = %+v, want %+v", name, got.Findings, want)
			}
			st := &State{Cards: []BoardCard{card}}
			if got := BuildPickupSummary(st); !strings.Contains(got, "  - GH-1 (issue 1): "+shown+"\n") {
				t.Errorf("%s: summary does not show %q:\n%s", name, shown, got)
			}
		}
	}
}

// A combined line whose marker starts past character 120 is stored whole and displayed from its marker, so the
// ruling stays visible; the stored value is unchanged by display (amended D3).
// spec: harness / Recorded decision lines
func TestCombinedLineDisplayedFromMarker(t *testing.T) {
	long := "Owner decision 2026-12-07 (recorded by claude on the owner's approval): placed in v0.4.17 Cleanup after the gate work lands. Ruling: keep the cap."
	if i := strings.Index(long, "Ruling:"); i <= 120 {
		t.Fatalf("marker at %d, want past the 120-character cut", i)
	}
	card := issue(1, cleanup, "Order: #1", withLabels("status:needs-decision"))
	card.Decision = extractDecisionSummary(forgeIssuePayload{CommentBodies: []string{long}}, card.Labels, card.Milestone)
	if card.Decision != long {
		t.Fatalf("decision = %q, want the whole line", card.Decision)
	}
	ms := &MilestoneSnapshot{Items: []MilestoneCount{{Title: cleanup, OpenIssues: 1}}}
	want := []QueueFinding{{Rule: "Q3", Issue: 1, Message: "status:needs-decision, but a decision is recorded: Ruling: keep the cap."}}
	if got := computeQueue([]BoardCard{card}, "github", ms, DefaultQueueMaxMilestoneIssues); !reflect.DeepEqual(got.Findings, want) {
		t.Errorf("findings = %+v, want %+v", got.Findings, want)
	}
	st := &State{Cards: []BoardCard{card}}
	if got := BuildPickupSummary(st); !strings.Contains(got, "  - GH-1 (issue 1): Ruling: keep the cap.\n") {
		t.Errorf("summary does not show the ruling from its marker:\n%s", got)
	}
	if card.Decision != long {
		t.Errorf("display changed the stored decision to %q", card.Decision)
	}
}
