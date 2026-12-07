package state

import (
	"slices"
	"testing"
)

// TestParseTasksMarkdownSpecExamples pins the tasks.md hold and stray-hold rules with literal documents and
// hand-read expected line numbers, independent of the parser's own task-line pattern (#476): a Hold: inside an
// open or wont-do task is a hold, one inside a done task is not, and a Hold: below the first "## " heading outside
// every task block is stray, as the scenario "Stray Hold below heading" says.
// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestParseTasksMarkdownSpecExamples(t *testing.T) {
	for _, tc := range []struct {
		name      string
		doc       string
		holdLines []int
		strays    []int
	}{
		{"open task with a hold", "# T\n\n## 1. Tasks\n\n- [ ] 1.1 Open\n  Hold: waiting on #12\n", []int{6}, nil},
		{"done task with a hold", "# T\n\n## 1. Tasks\n\n- [x] 1.1 Done\n  Hold: resolved\n", nil, nil},
		{"wont-do task with a hold", "# T\n\n## 1. Tasks\n\n- [~] 1.1 Skipped\n  Hold: skipped\n", []int{6}, nil},
		{"stray hold below the heading", "# T\n\n## 1. Tasks\n\nHold: waiting on #12\n- [ ] 1.1 Open\n", nil, []int{5}},
		{"hold above the first heading", "# T\nHold: preamble\n\n## 1. Tasks\n\n- [ ] 1.1 Open\n", nil, nil},
		{"hold on the task line", "## 1. Tasks\n- [ ] 1.1 Open Hold: inline\n", []int{2}, nil},
		{"blank line stays in the task", "## 1. Tasks\n- [ ] 1.1 Open\n\n  Hold: after blank\n", []int{4}, nil},
		{"dedented paragraph ends the task", "## 1. Tasks\n- [ ] 1.1 Open\nNote.\n  Hold: orphan\n", nil, []int{4}},
		{"hold on a nested task", "## 1. Tasks\n- [x] 1.1 Done\n  - [ ] 1.1.1 Open\n    Hold: nested\n", []int{4}, nil},
		{"next task ends the previous one", "## 1. Tasks\n- [ ] 1.1 A\n  Hold: a\n- [ ] 1.2 B\n", []int{3}, nil},
		{"CRLF line endings", "## 1. Tasks\r\n- [ ] 1.1 Open\r\n  Hold: crlf\r\n", []int{3}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ch, holds, err := ParseTasksMarkdown("tasks.md", []byte(tc.doc))
			if err != nil {
				t.Fatal(err)
			}
			var got []int
			for _, h := range holds {
				got = append(got, h.Line)
			}
			if !slices.Equal(got, tc.holdLines) {
				t.Errorf("hold lines = %v, want %v", got, tc.holdLines)
			}
			if !slices.Equal(ch.StrayHolds, tc.strays) {
				t.Errorf("stray holds = %v, want %v", ch.StrayHolds, tc.strays)
			}
		})
	}
}

// TestMergeForgeCardsSyncRules pins the sync's prune and keep rules with a literal before/batch/after history
// (#476), taken from the scenario's text: a sync drops legacy demo cards and its own provider's cards it no
// longer returns, keeps local dashboard cards and the other forge's cards, and keeps a cached hold reason only
// when the synced card has none.
// spec: openspec/specs/harness/spec.md#Requirement: Dual-forge GitHub and Gitea state sync
func TestMergeForgeCardsSyncRules(t *testing.T) {
	st := State{Cards: []BoardCard{
		{ID: "ATEAM-1", Number: 1, Title: "Universal CLI lifecycle hooks (Claude, Codex, Gemini) <5ms", Column: "done", Type: "epic", Agent: "gemini", Branch: "gemini/universal-hooks", Milestone: "v0.1 Foundation", Forge: "github"},
		{ID: "ATEAM-LOCAL-1", Title: "Local", Column: "backlog", Forge: "local"},
		{ID: "GT-9", Number: 9, Type: "issue", Column: "backlog", Forge: "gitea"},
		{ID: "GH-2", Number: 2, Type: "issue", Column: "backlog", Forge: "github"},
		{ID: "GH-3", Number: 3, Type: "issue", Column: "backlog", Forge: "github", HoldReason: "cached"},
		{ID: "GH-4", Number: 4, Type: "issue", Column: "backlog", Forge: "github", HoldReason: "old"},
	}}
	st.MergeForgeCards([]BoardCard{
		{ID: "GH-3", Number: 3, Type: "issue", Column: "in-progress", Forge: "github"},
		{ID: "GH-4", Number: 4, Type: "issue", Column: "backlog", Forge: "github", HoldReason: "new"},
		{ID: "GH-5", Number: 5, Type: "issue", Column: "backlog", Forge: "github"},
	}, ForgeGitHub)
	want := []struct{ id, column, hold string }{
		{"ATEAM-LOCAL-1", "backlog", ""},
		{"GT-9", "backlog", ""},
		{"GH-3", "in-progress", "cached"},
		{"GH-4", "backlog", "new"},
		{"GH-5", "backlog", ""},
	}
	check := func(step string) {
		t.Helper()
		if len(st.Cards) != len(want) {
			t.Fatalf("%s: cards = %+v, want %d cards", step, st.Cards, len(want))
		}
		for i, w := range want {
			c := st.Cards[i]
			if c.ID != w.id || c.Column != w.column || c.HoldReason != w.hold {
				t.Errorf("%s: card %d = {%s %s %q}, want %+v", step, i, c.ID, c.Column, c.HoldReason, w)
			}
		}
	}
	check("github sync")

	// An empty Gitea sync drops only the Gitea card.
	st.MergeForgeCards(nil, ForgeGitea)
	want = slices.Delete(want, 1, 2)
	check("empty gitea sync")
}
