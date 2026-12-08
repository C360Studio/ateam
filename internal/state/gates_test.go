package state

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

const testGateScript = "#!/usr/bin/env bash\nreadonly approval=gate-change-approved\nreadonly gate='^(Taskfile\\.yml$|internal/review/)'\n"

// spec: harness / Read-only owner gates and judge rulings on the board
func TestPRGateFiles(t *testing.T) {
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	writeRepoFile(t, repo, "scripts/gate-files.sh", testGateScript)
	writeRepoFile(t, repo, "Taskfile.yml", "version: '3'\ntasks: {}\n")
	writeRepoFile(t, repo, "README.md", "# r\n")
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "init")
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "main")

	commit := func(name string, edit func()) string {
		edit()
		gitIn(t, repo, "add", "-A")
		gitIn(t, repo, "commit", "-q", "-m", name)
		return gitIn(t, repo, "rev-parse", "HEAD")
	}
	branch := func(name string, edit func()) string {
		gitIn(t, repo, "checkout", "-q", "-b", name, "main")
		sha := commit(name, edit)
		gitIn(t, repo, "checkout", "-q", "main")
		return sha
	}
	taskHead := branch("task", func() { writeRepoFile(t, repo, "Taskfile.yml", "version: '3'\ntasks: {a: {}}\n") })
	docsHead := branch("docs", func() { writeRepoFile(t, repo, "README.md", "# r\nmore\n") })
	renameHead := branch("rename", func() { writeRepoFile(t, repo, "docs/.keep", ""); gitIn(t, repo, "mv", "Taskfile.yml", "docs/x.yml") })
	noScriptHead := branch("noscript", func() { gitIn(t, repo, "rm", "-q", "scripts/gate-files.sh") })

	for _, tc := range []struct {
		name, head string
		files      []string
		known      bool
	}{
		{name: "gate file changed", head: taskHead, files: []string{"Taskfile.yml"}, known: true},
		{name: "docs only", head: docsHead, known: true},
		{name: "renamed out of a gate path", head: renameHead, files: []string{"Taskfile.yml"}, known: true},
		{name: "script missing at the head", head: noScriptHead},
		{name: "head missing locally", head: "0123456789abcdef0123456789abcdef01234567"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files, known := prGateFiles(context.Background(), repo, "origin/main", tc.head)
			if known != tc.known || !reflect.DeepEqual(files, tc.files) {
				t.Fatalf("prGateFiles = %q, %v; want %q, %v", files, known, tc.files, tc.known)
			}
		})
	}
	if _, known := prGateFiles(context.Background(), repo, "origin/nope", taskHead); known {
		t.Fatal("a missing base ref must leave gate files unknown")
	}

	// The worktree's local head adds a gate-file commit the forge has not seen: the facts follow the forge head.
	gitIn(t, repo, "checkout", "-q", "-b", "ahead", "main")
	cardHead := commit("pushed", func() { writeRepoFile(t, repo, "README.md", "# pushed\n") })
	localHead := commit("unpushed", func() { writeRepoFile(t, repo, "internal/review/x.go", "package review\n") })
	st := &State{
		Git:   GitStatus{DefaultRemoteRef: "origin/main", Worktrees: []Worktree{{Path: repo, Branch: "ahead", Head: localHead}}},
		Cards: []BoardCard{{ID: "GH-PR-9", Type: "pr", Column: "in-review", Branch: "ahead", HeadSHA: cardHead}},
	}
	s := WorktreeSessions(context.Background(), st, repo)[0]
	if s.GateHead != cardHead || s.GateFilesUnknown || len(s.GateFiles) != 0 {
		t.Fatalf("session gate facts = head %s files %q unknown %v; want head %s, no files, known", s.GateHead, s.GateFiles, s.GateFilesUnknown, cardHead)
	}
	st.Cards[0].HeadSHA = localHead
	if s := WorktreeSessions(context.Background(), st, repo)[0]; !reflect.DeepEqual(s.GateFiles, []string{"internal/review/x.go"}) {
		t.Fatalf("at the pushed gate commit, gate files = %q", s.GateFiles)
	}
	st.Cards[0].Column = "done"
	if s := WorktreeSessions(context.Background(), st, repo)[0]; s.GateHead != "" || s.GateFilesUnknown {
		t.Fatalf("a closed PR carries no gate facts, got head %q unknown %v", s.GateHead, s.GateFilesUnknown)
	}
}

// spec: harness / Read-only owner gates and judge rulings on the board
func TestGateApprovedSHA(t *testing.T) {
	c := func(body string) forgeComment { return forgeComment{Body: body} }
	for _, tc := range []struct {
		name     string
		comments []forgeComment
		want     string
	}{
		{name: "none", comments: []forgeComment{c("looks good")}},
		{name: "newest wins", comments: []forgeComment{c("gate-change-approved: aaaaaaa"), c("gate-change-approved: bbbbbbbbbb\nposted on the owner's yes")}, want: "bbbbbbbbbb"},
		{name: "abbreviated and uppercase, after whitespace", comments: []forgeComment{c("\n  gate-change-approved: ABCDEF0")}, want: "abcdef0"},
		{name: "a later line of an ordinary comment does not count", comments: []forgeComment{c("gate-change-approved: 1234567"), c("Thanks.\ngate-change-approved: 89abcde")}, want: "1234567"},
		{name: "a newer approval for an older sha revokes", comments: []forgeComment{c("gate-change-approved: " + "fedcba9876543210fedcba9876543210fedcba98"), c("gate-change-approved: 0123456")}, want: "0123456"},
		{name: "too short", comments: []forgeComment{c("gate-change-approved: abc123")}},
		{name: "followed by a letter", comments: []forgeComment{c("gate-change-approved: abcdef0x")}},
		{name: "41 hex is not a sha", comments: []forgeComment{c("gate-change-approved: " + "0123456789abcdef0123456789abcdef012345678")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := gateApprovedSHA(tc.comments); got != tc.want {
				t.Fatalf("gateApprovedSHA = %q, want %q", got, tc.want)
			}
		})
	}
}

// spec: harness / Read-only owner gates and judge rulings on the board
func TestJudgeRulingsFromForgePayloads(t *testing.T) {
	at := time.Date(2026, 12, 8, 23, 30, 0, 0, time.UTC)
	ruling := "Question: Approve the proposal at sha256:abc?\n\nRuling: Yes. Approve D1(a).\n\nJudge: codex (gpt-6-astra, medium)."
	want := []Ruling{{Question: "Approve the proposal at sha256:abc?", Ruling: "Yes. Approve D1(a).", URL: "https://f/c/1", At: at}}

	// gh issue list: comments carry url and createdAt.
	gh, _ := json.Marshal([]map[string]string{
		{"body": "Ruling: placed in v1 alone, no question.", "url": "https://f/c/0", "createdAt": "2026-12-08T23:00:00Z"},
		{"body": ruling, "url": "https://f/c/1", "createdAt": "2026-12-08T23:30:00Z"},
		{"body": "Question: fenced?\n```\nRuling: not a ruling\n```", "url": "https://f/c/2", "createdAt": "2026-12-08T23:40:00Z"},
	})
	issue := mapForgeItemToCard(forgeIssuePayload{Number: 7, Title: "t", State: "OPEN", Comments: gh}, false, "github")
	if !reflect.DeepEqual(issue.Rulings, want) {
		t.Fatalf("GitHub issue rulings = %+v, want %+v", issue.Rulings, want)
	}

	// Gitea: comments carry html_url and created_at, on PRs through setPRComments and on issues through IssueComments.
	var gitea []forgeComment
	if err := json.Unmarshal([]byte(`[{"body":`+jsonString(ruling)+`,"html_url":"https://f/c/1","created_at":"2026-12-08T23:30:00Z"}]`), &gitea); err != nil {
		t.Fatal(err)
	}
	pr := forgeIssuePayload{Number: 8, Title: "p", State: "open", Head: &struct {
		Ref string `json:"ref"`
		SHA string `json:"sha,omitempty"`
	}{Ref: "claude/x", SHA: "abc"}}
	pr.setPRComments(gitea)
	if got := mapForgeItemToCard(pr, true, "gitea").Rulings; !reflect.DeepEqual(got, want) {
		t.Fatalf("Gitea PR rulings = %+v, want %+v", got, want)
	}
	if got := mapForgeItemToCard(forgeIssuePayload{Number: 9, Title: "i", State: "open", IssueComments: gitea}, false, "gitea").Rulings; !reflect.DeepEqual(got, want) {
		t.Fatalf("Gitea issue rulings = %+v, want %+v", got, want)
	}
}

// spec: harness / Read-only owner gates and judge rulings on the board
func TestMergeForgeCardsKeepsGateFieldsOnUnreadComments(t *testing.T) {
	cached := BoardCard{ID: "GH-PR-5", Type: "pr", Forge: "github", GateApprovedSHA: "abcdef0", Rulings: []Ruling{{Question: "q", Ruling: "r"}}}
	st := &State{Cards: []BoardCard{cached}}
	st.MergeForgeCards([]BoardCard{{ID: "GH-PR-5", Type: "pr", Forge: "github", CommentsUnread: true}}, ForgeGitHub)
	if got := st.Cards[0]; got.GateApprovedSHA != "abcdef0" || len(got.Rulings) != 1 {
		t.Fatalf("an unread sync dropped the gate fields: %+v", got)
	}
	st.MergeForgeCards([]BoardCard{{ID: "GH-PR-5", Type: "pr", Forge: "github"}}, ForgeGitHub)
	if got := st.Cards[0]; got.GateApprovedSHA != "" || got.Rulings != nil {
		t.Fatalf("a full read must replace the gate fields: %+v", got)
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
