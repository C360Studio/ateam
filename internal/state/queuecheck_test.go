package state

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func withLabels(labels ...string) func(*BoardCard) {
	return func(c *BoardCard) { c.Labels = append(c.Labels, labels...) }
}

func dependsOn(nums ...int) func(*BoardCard) {
	return func(c *BoardCard) { c.DependsOn = nums }
}

// Each case's want is written by hand from the rule in #416 design D2, never derived from computeQueue. Every
// milestone in these cases is ordered and holds a few open issues, so only the rule under test fires.
// spec: harness / Queue health checks
func TestComputeQueueRules(t *testing.T) {
	const desc = "Order: #1 -> #2 -> #3"
	calm := &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", OpenIssues: 3, ClosedIssues: 1}}}
	unread := func(c *BoardCard) { c.CommentsUnread = true }
	closed := func(c *BoardCard) { c.Column = "done" }
	decided := func(c *BoardCard) { c.Decision = "Decision: ship it" }
	elsewhere := func(c *BoardCard) { c.DependsOnElsewhere = true }
	cases := []struct {
		name  string
		cards []BoardCard
		ms    *MilestoneSnapshot
		want  []QueueFinding
	}{
		{
			name:  "Q1 hit: every blocker closed",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"), dependsOn(5)), issue(5, "A", desc, closed)},
			ms:    calm,
			want:  []QueueFinding{{Rule: "Q1", Issue: 1, Message: "status:blocked, but every Depends on: issue (#5) is closed"}},
		},
		{
			name:  "Q1 miss: one blocker still open",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"), dependsOn(5, 2)), issue(2, "A", desc)},
			ms:    calm,
		},
		{
			name:  "Q1 miss: the blocker is an open PR",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"), dependsOn(9)), pr(9)},
			ms:    calm,
		},
		{
			name:  "Q2 hit: blocked with no Depends on line",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"))},
			ms:    calm,
			want:  []QueueFinding{{Rule: "Q2", Issue: 1, Message: "status:blocked, but names no readable blocker (no Depends on: #n or <owner>/<repo>#n line)"}},
		},
		{
			name:  "Q2 miss: the only blocker is in another repository (#784)",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"), elsewhere)},
			ms:    calm,
		},
		{
			name:  "Q1 miss: local blocker closed, another repository's state unknown (#784)",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"), dependsOn(5), elsewhere), issue(5, "A", desc, closed)},
			ms:    calm,
		},
		{
			name:  "unread comments still win over a qualified blocker",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"), elsewhere, unread)},
			ms:    calm,
			want:  []QueueFinding{{Rule: "unread", Issue: 1, Message: "status:blocked, but its comments were not read, so its blocker is unknown"}},
		},
		{
			name:  "Q2 miss: not blocked and no Depends on",
			cards: []BoardCard{issue(1, "A", desc)},
			ms:    calm,
		},
		{
			name:  "unread comments replace Q1 and Q2",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"), unread)},
			ms:    calm,
			want:  []QueueFinding{{Rule: "unread", Issue: 1, Message: "status:blocked, but its comments were not read, so its blocker is unknown"}},
		},
		{
			name:  "Q3 hit: needs-decision with a recorded decision",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:needs-decision"), decided)},
			ms:    calm,
			want:  []QueueFinding{{Rule: "Q3", Issue: 1, Message: "status:needs-decision, but a decision is recorded: Decision: ship it"}},
		},
		{
			name:  "Q3 miss: needs-decision with none recorded",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:needs-decision"))},
			ms:    calm,
		},
		{
			name:  "Q4 hit: no milestone, and missing from Order",
			cards: []BoardCard{issue(1, "A", desc), issue(7, "", ""), issue(8, "A", desc)},
			ms:    calm,
			want: []QueueFinding{
				{Rule: "Q4", Issue: 7, Message: "unplaced: no milestone, or missing from its milestone's Order: line"},
				{Rule: "Q4", Issue: 8, Message: "unplaced: no milestone, or missing from its milestone's Order: line"},
			},
		},
		{
			name:  "Q5 hit: over the threshold",
			cards: []BoardCard{issue(1, "A", desc)},
			ms:    &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", OpenIssues: 16}}},
			want:  []QueueFinding{{Rule: "Q5", Milestone: "A", Message: "16 open issues, over queue.max_milestone_issues 15"}},
		},
		{
			name:  "Q5 miss: exactly at the threshold",
			cards: []BoardCard{issue(1, "A", desc)},
			ms:    &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", OpenIssues: 15}}},
		},
		{
			name:  "Q6 hit: open with no open issues",
			cards: []BoardCard{issue(1, "A", desc)},
			ms:    &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", OpenIssues: 1}, {Title: "Done", OpenIssues: 0, ClosedIssues: 4}}},
			want:  []QueueFinding{{Rule: "Q6", Milestone: "Done", Message: "open, with no open issues left: finished, not closed"}},
		},
		{
			name:  "Q7 hit: After names no open milestone, quoted as written",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "A", OpenIssues: 3},
				{Title: "B", Description: "Order: #9\nAfter: v0.4.12 Whole-review follow-ups.", OpenIssues: 1},
			}},
			want: []QueueFinding{{Rule: "Q7", Milestone: "B", Message: `After: names "v0.4.12 Whole-review follow-ups", which matches no milestone, open or closed`}},
		},
		{
			// No open issue card carries B's description, so only the milestones read can show its After: line.
			name:  "Q7 hit: on an open milestone with no open issues, beside its Q6",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "A", OpenIssues: 3},
				{Title: "B", Description: "After: Missing", OpenIssues: 0, ClosedIssues: 2},
			}},
			want: []QueueFinding{
				{Rule: "Q6", Milestone: "B", Message: "open, with no open issues left: finished, not closed"},
				{Rule: "Q7", Milestone: "B", Message: `After: names "Missing", which matches no milestone, open or closed`},
			},
		},
		{
			name:  "Q7 miss: After names an open milestone in another case",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "Alpha One", OpenIssues: 3},
				{Title: "B", Description: "After: alpha one", OpenIssues: 1},
			}},
		},
		{
			name:  "Q7 miss: After names an open milestone with no open issues",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "A", OpenIssues: 3},
				{Title: "B", Description: "After: Done", OpenIssues: 1},
				{Title: "Done", OpenIssues: 0, ClosedIssues: 4},
			}},
			want: []QueueFinding{{Rule: "Q6", Milestone: "Done", Message: "open, with no open issues left: finished, not closed"}},
		},
		{
			name:  "Q7 miss: After names a closed milestone in another case",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{
				Items:  []MilestoneCount{{Title: "A", OpenIssues: 3}, {Title: "B", Description: "After: v0.6.0 watch ui", OpenIssues: 1}},
				Closed: []string{"v0.5.0 Svelte / JS / TS support", "v0.6.0 Watch UI"},
			},
		},
		{
			name:  "Q7 hit: After names neither an open nor a closed milestone",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{
				Items:  []MilestoneCount{{Title: "A", OpenIssues: 3}, {Title: "B", Description: "After: v0.6.0 Watch", OpenIssues: 1}},
				Closed: []string{"v0.6.0 Watch UI"},
			},
			want: []QueueFinding{{Rule: "Q7", Milestone: "B", Message: `After: names "v0.6.0 Watch", which matches no milestone, open or closed`}},
		},
		{
			name:  "Q8 hit: Order: lines list different issues, After: lines name different titles",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "A", OpenIssues: 3},
				{Title: "B", Description: "Order: #1 -> #2\nOrder: #2 -> #1", OpenIssues: 2},
				{Title: "C", Description: "Order: #5\nAfter: A\nAfter: line moved to A by claude", OpenIssues: 1},
			}},
			want: []QueueFinding{
				{Rule: "Q8", Milestone: "B", Message: "Order: lines list different issues (#1, #2; #2, #1), so next reads no order"},
				{Rule: "Q8", Milestone: "C", Message: `After: lines name different titles (["A" "line moved to A by claude"]), so next reads the first`},
			},
		},
		{
			name:  "Q8 miss: a repeat, a case change, and lines outside the counted rank",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "A", OpenIssues: 3},
				{Title: "B", Description: "Order: #1 -> #2\n**Order:** #1 -> #2\nOld. Order: #2 -> #1\n> Order: #9\nAfter: a\nAfter: A\n> After: Gone", OpenIssues: 2},
			}},
		},
		{
			name:  "Q8 hit: a lossy line does not hide a conflict, at either rank",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "A", OpenIssues: 3},
				{Title: "B", Description: "Order: #1\nOrder: #2\nOrder: #3 > #4", OpenIssues: 2},
				{Title: "C", Description: "X. Order: #1\nY. Order: #2\nZ. Order: #3 > #4", OpenIssues: 2},
			}},
			want: []QueueFinding{
				{Rule: "Q8", Milestone: "B", Message: "Order: lines list different issues (#1; #2), so next reads no order"},
				{Rule: "Q8", Milestone: "C", Message: "Order: lines list different issues (#1; #2), so next reads no order"},
			},
		},
		{
			name:  "Q8 miss: empty After: above a quote, quoted list items, a lower-rank conflict, a lossy line beside identical lists",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "A", OpenIssues: 3},
				{Title: "B", Description: "After:\n> After: Old\nAfter: A", OpenIssues: 1},
				{Title: "C", Description: "- > Order: #1\nOrder: #2\n* > **Order:** #3", OpenIssues: 1},
				{Title: "D", Description: "Order: #1\nOld. Order: #2", OpenIssues: 1},
				{Title: "E", Description: "Order: #1 -> #2\nOrder: #1 -> #2\nOrder: #3 > #4", OpenIssues: 1},
			}},
		},
		{
			name:  "Q7 miss and Q8 hit: titles with a leading _ or * are read as written",
			cards: []BoardCard{issue(1, "A", desc)},
			ms: &MilestoneSnapshot{Items: []MilestoneCount{
				{Title: "A", OpenIssues: 3},
				{Title: "_Alpha", OpenIssues: 1},
				{Title: "Alpha", OpenIssues: 1},
				{Title: "B", Description: "After: _Alpha", OpenIssues: 1},
				{Title: "C", Description: "After: *_Alpha\nAfter: __", OpenIssues: 1},
				{Title: "D", Description: "After: _Alpha\nAfter: Alpha", OpenIssues: 1},
			}},
			want: []QueueFinding{
				{Rule: "Q7", Milestone: "C", Message: `After: names "*_Alpha", which matches no milestone, open or closed`},
				{Rule: "Q8", Milestone: "C", Message: `After: lines name different titles (["*_Alpha" "__"]), so next reads the first`},
				{Rule: "Q8", Milestone: "D", Message: `After: lines name different titles (["_Alpha" "Alpha"]), so next reads the first`},
			},
		},
		{
			name:  "Q7 miss: no After line",
			cards: []BoardCard{issue(1, "A", desc)},
			ms:    &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", Description: "Order: #1 -> #2", OpenIssues: 3}}},
		},
		{
			name:  "closed issues are never findings",
			cards: []BoardCard{issue(1, "A", desc, withLabels("status:blocked"), closed), issue(7, "", "", closed)},
			ms:    calm,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := computeQueue(tc.cards, "github", tc.ms, DefaultQueueMaxMilestoneIssues)
			if got.Unavailable != "" || !reflect.DeepEqual(got.Findings, tc.want) {
				t.Errorf("computeQueue findings =\n%+v (unavailable %q)\nwant\n%+v", got.Findings, got.Unavailable, tc.want)
			}
		})
	}
}

// spec: harness / Queue health checks
func TestQueueUnavailable(t *testing.T) {
	if got := (&State{Forge: ForgeConfig{Provider: ForgeGitHub}}).ComputeQueue(); got.Unavailable != NextNotSynced || got.Field() != "unavailable" {
		t.Errorf("unsynced queue = %+v field %q, want not synced and unavailable", got, got.Field())
	}
	cards := []BoardCard{issue(7, "", "")}
	// Never read: the issue rules still run, but the count is not shown as if Q5 to Q7 were clean.
	if got := computeQueue(cards, "github", nil, 15); got.Unavailable != "milestones not read" || got.Field() != "unavailable" || len(got.Findings) != 1 {
		t.Errorf("no milestone snapshot = %+v field %q, want unavailable with the Q4 finding kept", got, got.Field())
	}
	st := &State{}
	st.SetForgeMilestones(ForgeGitHub, []MilestoneCount{{Title: "A", Description: "After: Missing", OpenIssues: 0}}, nil)
	st.SetForgeMilestones(ForgeGitHub, nil, errors.New("gh api milestones: exit status 1"))
	// The older list would give Q6 and Q7 for A; only the Q4 finding may remain.
	if got := computeQueue(cards, "github", st.ForgeMilestones[ForgeGitHub], 15); got.Unavailable != "milestones not read: gh api milestones: exit status 1" || len(got.Findings) != 1 {
		t.Errorf("an unsuccessful read kept the older list: %+v", got)
	}
}

// A closed milestone only satisfies After: lines: Q5, Q6 and next never see it (#740). Expected values are literals.
// spec: harness / Queue health checks
func TestClosedMilestonesOnlySatisfyAfter(t *testing.T) {
	st := &State{Forge: ForgeConfig{Provider: ForgeGitHub}}
	st.MergeForgeCards([]BoardCard{issue(1, "B", "Order: #1")}, ForgeGitHub)
	st.SetForgeMilestones(ForgeGitHub, []MilestoneCount{
		{Title: "B", State: "open", Description: "After: A", OpenIssues: 1},
		// Finished and over the threshold: as an open milestone it would give Q5 or Q6.
		{Title: "A", State: "closed", OpenIssues: 0, ClosedIssues: 4},
		{Title: "Old", State: "closed", OpenIssues: 16},
	}, nil)
	snap := st.ForgeMilestones[ForgeGitHub]
	wantItems := []MilestoneCount{{Title: "B", State: "open", Description: "After: A", OpenIssues: 1}}
	if !reflect.DeepEqual(snap.Items, wantItems) || !reflect.DeepEqual(snap.Closed, []string{"A", "Old"}) {
		t.Fatalf("snapshot items %+v closed %q, want only B open and A, Old closed", snap.Items, snap.Closed)
	}
	if got := computeQueue(st.Cards, "github", snap, DefaultQueueMaxMilestoneIssues); got.Unavailable != "" || len(got.Findings) != 0 {
		t.Errorf("queue with closed A and Old = %+v, want no finding", got)
	}
	if got := st.ComputeNextIn("Old"); got.None != "no such milestone: Old" {
		t.Errorf("scoped next on a closed milestone = %+v, want no such milestone", got)
	}
	// A cache written before closed titles were kept has none, so Q7 reports as it did.
	old := &MilestoneSnapshot{Items: []MilestoneCount{{Title: "B", Description: "After: A", OpenIssues: 1}}}
	want := []QueueFinding{{Rule: "Q7", Milestone: "B", Message: `After: names "A", which matches no milestone, open or closed`}}
	if got := computeQueue(st.Cards, "github", old, DefaultQueueMaxMilestoneIssues); !reflect.DeepEqual(got.Findings, want) {
		t.Errorf("older cache findings = %+v, want %+v", got.Findings, want)
	}
}

// spec: harness / Queue health checks
func TestQueueSurfaces(t *testing.T) {
	st := &State{Forge: ForgeConfig{Provider: ForgeGitHub}, QueueMaxMilestoneIssues: 2}
	st.MergeForgeCards([]BoardCard{issue(1, "A", "Order: #1"), issue(7, "", "")}, ForgeGitHub)
	if got := BuildPickupSummary(st); !strings.Contains(got, "| next=#1 | queue=unavailable | build=") {
		t.Fatalf("summary without milestones:\n%s", got)
	}
	st.SetForgeMilestones(ForgeGitHub, []MilestoneCount{{Title: "A", OpenIssues: 3}}, nil)
	if got := BuildPickupSummary(st); !strings.Contains(got, "| next=#1 | queue=2 | build=") {
		t.Fatalf("summary with a Q4 and a Q5 (threshold 2) finding:\n%s", got)
	}
	res := st.ComputeQueue()
	if got, want := res.Format(), "Q4 #7 unplaced: no milestone, or missing from its milestone's Order: line\nQ5 A 3 open issues, over queue.max_milestone_issues 2\n"; got != want {
		t.Errorf("Format =\n%q\nwant\n%q", got, want)
	}
	if got, want := res.DoctorLine(), "queue: 2 finding(s); run ateam state queue-check"; got != want {
		t.Errorf("DoctorLine = %q, want %q", got, want)
	}
	if got, want := (QueueResult{}).Format(), "queue: no findings\n"; got != want {
		t.Errorf("empty Format = %q, want %q", got, want)
	}
	if got, want := (QueueResult{Unavailable: "not synced"}).DoctorLine(), "queue: unavailable (not synced); run ateam state queue-check"; got != want {
		t.Errorf("unavailable DoctorLine = %q, want %q", got, want)
	}
}

// spec: harness / Queue health checks
func TestQueueSettings(t *testing.T) {
	cases := []struct {
		json    string
		want    int
		wantErr string
	}{
		{json: `{"version":1}`, want: 15},
		{json: `{"version":1,"queue":{"max_milestone_issues":8}}`, want: 8},
		{json: `{"version":1,"queue":{"max_milestone_issues":0}}`, wantErr: "queue.max_milestone_issues must be a positive integer, got 0"},
		{json: `{"version":1,"queue":{"max_milestone_issues":-3}}`, wantErr: "queue.max_milestone_issues must be a positive integer, got -3"},
		{json: `{"version":1,"queue":{"max_milestone_issues":"9"}}`, wantErr: "cannot unmarshal string"},
		{json: `{"version":1,"queue":{"max_open":9}}`, wantErr: `unknown field "max_open"`},
	}
	for _, tc := range cases {
		s, err := parseSettings([]byte(tc.json))
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("parseSettings(%s) error = %v, want %q", tc.json, err, tc.wantErr)
			}
			continue
		}
		if err != nil || s.queueMaxMilestoneIssues() != tc.want {
			t.Errorf("parseSettings(%s) = %d, %v; want %d", tc.json, s.queueMaxMilestoneIssues(), err, tc.want)
		}
	}
	// Refresh copies the committed value into the cache, so the hook applies it without reading the file.
	root := t.TempDir()
	if err := os.MkdirAll(root+"/.agents", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root+"/"+SettingsPath, []byte(`{"version":1,"queue":{"max_milestone_issues":4}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := Refresh(context.Background(), root, false)
	if err != nil {
		t.Fatal(err)
	}
	if st.QueueMaxMilestoneIssues != 4 {
		t.Errorf("Refresh cached queue_max_milestone_issues = %d, want 4", st.QueueMaxMilestoneIssues)
	}
}

// spec: harness / Queue health checks
func TestGitHubMilestonesRead(t *testing.T) {
	log := installForgeCLI(t, "gh", `case "$*" in
api*milestones*state,\ description*) printf '%s\n%s\n' '{"title":"A","state":"open","description":"After: Z","open_issues":3,"closed_issues":1}' '{"title":"Done","state":"closed","description":"","open_issues":0,"closed_issues":4}'; exit 0;;
api*milestones*) printf '%s\n%s\n' '{"title":"A","open_issues":3,"closed_issues":1}' '{"title":"Done","open_issues":0,"closed_issues":4}'; exit 0;;
esac
exit 1
`)
	got, err := SyncForgeMilestones(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"})
	if err != nil {
		t.Fatal(err)
	}
	// The fake gh, like gh's --jq projection, returns state and description only when the read asks for them.
	want := []MilestoneCount{{Title: "A", State: "open", Description: "After: Z", OpenIssues: 3, ClosedIssues: 1}, {Title: "Done", State: "closed", OpenIssues: 0, ClosedIssues: 4}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("milestones = %+v, want %+v", got, want)
	}
	_, calls := readListCalls(t, log)
	if len(calls) != 1 || !strings.Contains(calls[0], "api --paginate repos/o/r/milestones?state=all&per_page=100") {
		t.Errorf("gh calls = %q, want one paginated read of o/r's milestones in every state", calls)
	}
	installForgeCLI(t, "gh", "exit 1\n")
	if _, err := SyncForgeMilestones(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}); err == nil {
		t.Error("a gh failure returned no error, so the queue would read it as zero milestones")
	}
}

// spec: harness / Queue health checks
func TestGiteaMilestonesRead(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/c360/ateam/milestones" || r.URL.Query().Get("state") != "all" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.URL.Query().Get("page") {
		case "1":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"title": "A", "state": "open", "description": "After: Z", "open_issues": 2, "closed_issues": 5}})
		case "2":
			// A closed milestone sharing an open one's title is a different milestone, not a repeated page.
			_ = json.NewEncoder(w).Encode([]map[string]any{{"title": "B", "state": "open", "open_issues": 0, "closed_issues": 1}, {"title": "A", "state": "closed", "closed_issues": 2}})
		default:
			_ = json.NewEncoder(w).Encode([]map[string]any{})
		}
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cfg := ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "c360", Repo: "ateam"}
	got, err := SyncForgeMilestones(ctx, t.TempDir(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := []MilestoneCount{
		{Title: "A", State: "open", Description: "After: Z", OpenIssues: 2, ClosedIssues: 5},
		{Title: "B", State: "open", OpenIssues: 0, ClosedIssues: 1},
		{Title: "A", State: "closed", ClosedIssues: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("milestones = %+v, want %+v (both pages)", got, want)
	}
	if _, err := SyncForgeMilestones(ctx, t.TempDir(), ForgeConfig{Provider: ForgeGitea}); err == nil {
		t.Error("a Gitea forge with no target returned milestones, want unavailable")
	}
	srv.Close()
	if _, err := SyncForgeMilestones(ctx, t.TempDir(), cfg); err == nil {
		t.Error("an unreachable Gitea returned no error, so the queue would read it as zero milestones")
	}
}
