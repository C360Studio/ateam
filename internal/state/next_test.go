package state

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// issue and pr build open cached cards on the GitHub forge; the oracle in each case below is the expected answer
// written by hand from the scenario, not derived from computeNext.
func issue(n int, milestone, desc string, opts ...func(*BoardCard)) BoardCard {
	c := BoardCard{ID: "GH-" + itoa(n), Number: n, Title: "issue " + itoa(n), Column: "backlog", Type: "issue", Forge: "github", Milestone: milestone, MilestoneDescription: desc}
	for _, o := range opts {
		o(&c)
	}
	return c
}

func pr(n int, claims ...int) BoardCard {
	return BoardCard{ID: "GH-PR-" + itoa(n), Number: n, Title: "pr", Column: "in-progress", Type: "pr", Forge: "github", Claims: claims}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func closed(c *BoardCard)             { c.Column = "done" }
func label(l string) func(*BoardCard) { return func(c *BoardCard) { c.Labels = append(c.Labels, l) } }
func deps(n ...int) func(*BoardCard)  { return func(c *BoardCard) { c.DependsOn = n } }
func unread(c *BoardCard)             { c.CommentsUnread = true }
func otherForge(c *BoardCard)         { c.Forge = "gitea" }

const descA = "First things. Order: #1 -> #2 -> #3"

func nextCases() []struct {
	name  string
	cards []BoardCard
	want  NextResult
} {
	return []struct {
		name  string
		cards []BoardCard
		want  NextResult
	}{
		{
			name:  "claimed and dependent issues are skipped",
			cards: []BoardCard{issue(1, "A", descA), issue(2, "A", descA, deps(1)), issue(3, "A", descA), pr(9, 1)},
			want: NextResult{Milestone: "A", Number: 3, Title: "issue 3", Skipped: []NextSkip{
				{Number: 1, Reason: "claimed by #9"}, {Number: 2, Reason: "waits on #1"}}},
		},
		{
			name:  "a closed dependency does not hold an issue back",
			cards: []BoardCard{issue(2, "A", descA, deps(1)), issue(1, "A", descA, closed)},
			want:  NextResult{Milestone: "A", Number: 2, Title: "issue 2", Skipped: []NextSkip{{Number: 1, Reason: "closed"}}},
		},
		{
			name: "decision and blocked labels are skipped",
			cards: []BoardCard{issue(1, "A", descA, label("status:needs-decision")), issue(2, "A", descA, label("status:blocked")),
				issue(3, "A", descA)},
			want: NextResult{Milestone: "A", Number: 3, Title: "issue 3", Skipped: []NextSkip{
				{Number: 1, Reason: "status:needs-decision"}, {Number: 2, Reason: "status:blocked"}}},
		},
		{
			name:  "an ordered issue moved to another milestone is skipped",
			cards: []BoardCard{issue(1, "A", descA, closed), issue(2, "B", ""), issue(3, "A", descA)},
			want: NextResult{Milestone: "A", Number: 3, Title: "issue 3", Skipped: []NextSkip{
				{Number: 1, Reason: "closed"}, {Number: 2, Reason: "in milestone B"}}, NoOrder: []string{"B"}},
		},
		{
			// Review of PR #419: A keeps its description through unplaced #9 after its last ordered issue moved to B.
			name:  "moving the last ordered issue finishes its old milestone",
			cards: []BoardCard{issue(9, "A", "Order: #1"), issue(1, "B", "After: A\nOrder: #1")},
			want:  NextResult{Milestone: "B", Number: 1, Title: "issue 1", Unplaced: []int{9}},
		},
		{
			name:  "nothing startable stops in the milestone",
			cards: []BoardCard{issue(1, "A", descA, label("status:blocked")), issue(4, "B", "After: A\nOrder: #4")},
			want: NextResult{Milestone: "A", None: "all of A skipped", Skipped: []NextSkip{
				{Number: 1, Reason: "status:blocked"}, {Number: 2, Reason: "closed"}, {Number: 3, Reason: "closed"}}},
		},
		{
			name:  "After: orders milestones",
			cards: []BoardCard{issue(4, "B", "After: A\nOrder: #4"), issue(2, "A", descA)},
			want:  NextResult{Milestone: "A", Number: 2, Title: "issue 2", Skipped: []NextSkip{{Number: 1, Reason: "closed"}}},
		},
		{
			name:  "a finished milestone drops out",
			cards: []BoardCard{issue(4, "B", "After: A\nOrder: #4"), issue(1, "A", descA, closed), issue(5, "A", descA)},
			want:  NextResult{Milestone: "B", Number: 4, Title: "issue 4", Unplaced: []int{5}},
		},
		{
			name:  "two roots are ambiguous",
			cards: []BoardCard{issue(1, "A", descA), issue(4, "B", "Order: #4")},
			want:  NextResult{None: NextAmbiguous},
		},
		{
			name:  "After: loops are a cycle",
			cards: []BoardCard{issue(1, "A", "After: B\n"+descA), issue(4, "B", "After: A\nOrder: #4")},
			want:  NextResult{None: NextCycle},
		},
		{
			name:  "a milestone after itself is a cycle",
			cards: []BoardCard{issue(1, "A", "After: a\n"+descA)},
			want:  NextResult{None: NextCycle},
		},
		{
			name:  "no Order: line anywhere",
			cards: []BoardCard{issue(1, "A", "scheduled after v0.4"), issue(2, "", "")},
			want:  NextResult{None: NextNoOrdered, Unplaced: []int{2}, NoOrder: []string{"A"}},
		},
		{
			name:  "unread comments name nothing",
			cards: []BoardCard{issue(1, "A", descA, unread)},
			want:  NextResult{Milestone: "A", None: NextDepsUnread},
		},
		{
			name:  "unplaced issues are listed and never named",
			cards: []BoardCard{issue(7, "A", descA), issue(8, "", ""), issue(2, "A", descA)},
			want:  NextResult{Milestone: "A", Number: 2, Title: "issue 2", Skipped: []NextSkip{{Number: 1, Reason: "closed"}}, Unplaced: []int{7, 8}},
		},
		{
			// #610: the review's reproduction, B came first with NoOrder [A].
			name:  "an emphasised Order: line orders its milestone",
			cards: []BoardCard{issue(1, "A", "**Order:** #1 -> #2"), issue(2, "A", "**Order:** #1 -> #2"), issue(3, "B", "After: A\nOrder: #3")},
			want:  NextResult{Milestone: "A", Number: 1, Title: "issue 1"},
		},
		{
			name:  "a milestone waited on with no order stops next",
			cards: []BoardCard{issue(1, "A", "notes only"), issue(3, "B", "**After:** a\nOrder: #3")},
			want:  NextResult{Milestone: "A", None: NextNoOrder, NoOrder: []string{"A"}},
		},
		{
			name:  "a lossy Order: line waited on stops next",
			cards: []BoardCard{issue(1, "A", "Order: #1 > #2"), issue(2, "A", "Order: #1 > #2"), issue(3, "B", "After: A\nOrder: #3")},
			want:  NextResult{Milestone: "A", None: NextNoOrder, NoOrder: []string{"A"}},
		},
		{
			name:  "an unordered milestone nobody waits on does not stop next",
			cards: []BoardCard{issue(1, "A", "notes only"), issue(3, "B", "Order: #3")},
			want:  NextResult{Milestone: "B", Number: 3, Title: "issue 3", NoOrder: []string{"A"}},
		},
		{
			name: "the first waited-on milestone by title is named whatever the card order",
			cards: []BoardCard{issue(5, "D", "After: C\nOrder: #5"), issue(4, "C", "notes"), issue(3, "B", "After: A\nOrder: #3"),
				issue(1, "A", "notes")},
			want: NextResult{Milestone: "A", None: NextNoOrder, NoOrder: []string{"A", "C"}},
		},
		{
			name:  "other forges are ignored",
			cards: []BoardCard{issue(1, "A", descA, otherForge), issue(2, "A", descA)},
			want:  NextResult{Milestone: "A", Number: 2, Title: "issue 2", Skipped: []NextSkip{{Number: 1, Reason: "closed"}}},
		},
	}
}

// spec: harness / Shared computed next issue
func TestComputeNextReasons(t *testing.T) {
	for _, tc := range nextCases() {
		t.Run(tc.name, func(t *testing.T) {
			if got := computeNext(tc.cards, "github"); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("computeNext =\n%+v\nwant\n%+v", got, tc.want)
			}
		})
	}
}

// spec: harness / Milestone-scoped next issue
func TestComputeNextScopedToMilestone(t *testing.T) {
	// Expected results are written by hand from each scenario; descB orders two issues in milestone B.
	const descB = "Order: #4 -> #5"
	ambiguous := []BoardCard{issue(1, "A", descA), issue(4, "B", descB), issue(5, "B", descB), pr(9, 4)}
	withUnordered := []BoardCard{issue(1, "A", descA), issue(7, "C", "no order here")}
	prefixed := []BoardCard{issue(4, "v0.4.13 Review, judge", "Order: #4"), issue(6, "v0.4.1 fixes", "Order: #6")}
	prefixTitles := []string{"v0.4.1 fixes", "v0.4.13 Review, judge", "v0.5 later"}
	for _, tc := range []struct {
		name, milestone string
		cards           []BoardCard
		listed          []string
		want            NextResult
	}{
		{
			name: "unscoped stays ambiguous", milestone: "", cards: ambiguous,
			want: NextResult{None: NextAmbiguous},
		},
		{
			name: "a named milestone is walked on its own, title case ignored", milestone: "b", cards: ambiguous,
			want: NextResult{Milestone: "B", Number: 5, Title: "issue 5", Skipped: []NextSkip{{Number: 4, Reason: "claimed by #9"}}},
		},
		{
			name: "a named milestone ignores its After: line", milestone: "B",
			cards: []BoardCard{issue(1, "A", descA), issue(4, "B", "After: A\nOrder: #4")},
			want:  NextResult{Milestone: "B", Number: 4, Title: "issue 4"},
		},
		{
			name: "a named milestone without an order", milestone: "C", cards: withUnordered,
			want: NextResult{Milestone: "C", None: NextNoOrder, NoOrder: []string{"C"}},
		},
		{
			name: "an unknown title", milestone: "v9", cards: withUnordered,
			want: NextResult{None: "no such milestone: v9", NoOrder: []string{"C"}},
		},
		{
			name: "a listed milestone with no open issue", milestone: "A",
			cards: []BoardCard{issue(1, "A", descA, closed), issue(4, "B", descB)}, listed: []string{"A", "B"},
			want: NextResult{Milestone: "A", None: NextNoOpenIssue},
		},
		{
			// The D2 fallback: with no listing, a milestone with no open issue is not known.
			name: "an empty milestone without the listing", milestone: "A",
			cards: []BoardCard{issue(1, "A", descA, closed), issue(4, "B", descB)},
			want:  NextResult{None: "no such milestone: A"},
		},
		{
			name: "a unique prefix followed by a space", milestone: "v0.4.13", cards: prefixed, listed: prefixTitles,
			want: NextResult{Milestone: "v0.4.13 Review, judge", Number: 4, Title: "issue 4"},
		},
		{
			name: "a prefix followed by a digit is not a match", milestone: "v0.4.1", cards: prefixed, listed: prefixTitles,
			want: NextResult{Milestone: "v0.4.1 fixes", Number: 6, Title: "issue 6"},
		},
		{
			// Without the whole-title match first, "v1" would resolve to "v1 a" by prefix.
			name: "a whole title wins over a prefix", milestone: "v1", listed: []string{"v1", "v1 a"},
			want: NextResult{Milestone: "v1", None: NextNoOpenIssue},
		},
		{
			// Case is ignored in a prefix as in a whole title (#623 D7).
			name: "a prefix ignores letter case", milestone: "V0.4.13", cards: prefixed, listed: prefixTitles,
			want: NextResult{Milestone: "v0.4.13 Review, judge", Number: 4, Title: "issue 4"},
		},
		{
			name: "a prefix ignoring case keeps the following-space boundary", milestone: "V0.4.1", cards: prefixed, listed: prefixTitles,
			want: NextResult{Milestone: "v0.4.1 fixes", Number: 6, Title: "issue 6"},
		},
		{
			name: "a prefix on a listed milestone with no open issue", milestone: "v0.5", cards: prefixed, listed: prefixTitles,
			want: NextResult{Milestone: "v0.5 later", None: NextNoOpenIssue},
		},
		{
			name: "an ambiguous prefix names each title", milestone: "v1", listed: []string{"v1 b", "v1 a, c", "v10 x"},
			want: NextResult{None: `ambiguous milestone: v1 matches "v1 a, c", "v1 b"`},
		},
		{
			name: "every ordered issue in the named milestone skipped", milestone: "A",
			cards: []BoardCard{issue(1, "A", descA, label("status:blocked"))},
			want: NextResult{Milestone: "A", None: "all of A skipped", Skipped: []NextSkip{
				{Number: 1, Reason: "status:blocked"}, {Number: 2, Reason: "closed"}, {Number: 3, Reason: "closed"}}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := computeNextIn(tc.cards, "github", tc.milestone, tc.listed); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("computeNextIn(%q) =\n%+v\nwant\n%+v", tc.milestone, got, tc.want)
			}
		})
	}
	if got := (&State{}).ComputeNextIn("A"); got.None != NextNotSynced {
		t.Fatalf("unsynced scoped next = %+v, want %q", got, NextNotSynced)
	}
	// ComputeNextIn reads the active forge's synced listing: B has no open issue and is known only from it.
	st := &State{Forge: ForgeConfig{Provider: ForgeGitHub}}
	st.MergeForgeCards([]BoardCard{issue(1, "A", descA)}, ForgeGitHub)
	if got := st.ComputeNextIn("B"); got.None != "no such milestone: B" {
		t.Fatalf("scoped next without a listing = %+v", got)
	}
	st.SetForgeMilestones(ForgeGitHub, []MilestoneCount{{Title: "A"}, {Title: "B later"}}, nil)
	if got := st.ComputeNextIn("B"); got.Milestone != "B later" || got.None != NextNoOpenIssue {
		t.Fatalf("scoped next with a listing = %+v, want B later and %q", got, NextNoOpenIssue)
	}
}

// spec: harness / Shared computed next issue
func TestComputeNextIgnoresCardOrder(t *testing.T) {
	// Two sessions reading one sync must get one answer whatever order the cache holds the cards in.
	rng := rand.New(rand.NewSource(418))
	for _, tc := range nextCases() {
		want := computeNext(tc.cards, "github")
		for range 50 {
			shuffled := append([]BoardCard(nil), tc.cards...)
			rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
			if got := computeNext(shuffled, "github"); !reflect.DeepEqual(got, want) {
				t.Fatalf("%s: shuffled result %+v, want %+v", tc.name, got, want)
			}
		}
	}
}

// spec: harness / Shared computed next issue
func TestNextParsers(t *testing.T) {
	if got, ok := parseOrder("Optional work, ahead of v0.4.7. Order: #418 -> #416 -> #287"); !ok || !reflect.DeepEqual(got, []int{418, 416, 287}) {
		t.Errorf("mid-line Order: = %v, %v", got, ok)
	}
	if _, ok := parseOrder("in order: the first two"); ok {
		t.Error("prose 'order:' without an issue list read as an Order: line")
	}
	if got := parseAfter("Some prose.\nAfter: v0.4.6 Queue health and coordinator\nOrder: #1"); got != "v0.4.6 Queue health and coordinator" {
		t.Errorf("After: = %q", got)
	}
	if got, _ := parseDependsOn("", "body without one", "Depends on: #418 (shared next). Related: #411.", "- **Depends on:** #5, #6"); !reflect.DeepEqual(got, []int{418, 5, 6}) {
		t.Errorf("Depends on: = %v, want [418 5 6]", got)
	}
	if got, _ := parseDependsOn("", "This depends on: #3 in prose"); got != nil {
		t.Errorf("mid-line prose read as Depends on: %v", got)
	}
	if got := parseClaims("Closes #418\nfixes #2, resolved #3 and Addresses: #4; see #5", ""); !reflect.DeepEqual(got, []int{418, 2, 3, 4}) {
		t.Errorf("claims = %v, want [418 2 3 4]", got)
	}
}

// TestOrderLineSpellings: every Order: spelling #610 names, with the issue list a reader of the line would write down
// by hand, or no order when the line would lose an issue (D2). The label leniency is shared with After: and
// Depends on: (D1), checked in TestLabelLeniencyIsShared.
//
// spec: harness / Shared computed next issue
func TestOrderLineSpellings(t *testing.T) {
	for _, tc := range []struct {
		desc string
		want []int
		ok   bool
	}{
		{"Order: #1 -> #2", []int{1, 2}, true},
		{"**Order:** #1 -> #2", []int{1, 2}, true},
		{"_Order:_ #1 -> #2", []int{1, 2}, true},
		{"- __Order:__ #1 → #2, #3", []int{1, 2, 3}, true},
		{"Prose first. order: #7", []int{7}, true},
		{"Order: #1 -> #2.\n#3 is deferred, see #4", []int{1, 2}, true},
		{"Order: #1 -> #2 then the rest", []int{1, 2}, true},
		{"Order: #1 > #2", nil, false},
		{"Order: #1, #2 and #3", nil, false},
		{"Order: #1 -> #2 (see #99)", nil, false},
		{"Order: [#1](https://example.test/1) -> #2", nil, false},
		{"Border: #1", nil, false},
		{"in order: the first two", nil, false},
	} {
		got, ok := parseOrder(tc.desc)
		if ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("parseOrder(%q) = %v, %v; want %v, %v", tc.desc, got, ok, tc.want, tc.ok)
		}
	}
}

// spec: harness / Shared computed next issue
func TestLabelLeniencyIsShared(t *testing.T) {
	for _, emph := range []string{"", "**", "_", "__"} {
		order, ok := parseOrder(emph + "Order:" + emph + " #1 -> #2")
		after := parseAfter(emph + "After:" + emph + " v1 Title")
		depends, _ := parseDependsOn("", emph+"Depends on:"+emph+" #5, #6")
		if !ok || !reflect.DeepEqual(order, []int{1, 2}) || after != "v1 Title" || !reflect.DeepEqual(depends, []int{5, 6}) {
			t.Errorf("emphasis %q: Order %v %v, After %q, Depends on %v", emph, order, ok, after, depends)
		}
	}
}

// spec: harness / Shared computed next issue
func TestPickupLineShowsNext(t *testing.T) {
	st := &State{Forge: ForgeConfig{Provider: ForgeGitHub}}
	if got := BuildPickupSummary(st); !strings.Contains(got, "| holds=0 | next=none (not synced) | queue=unavailable | build=") {
		t.Fatalf("unsynced summary:\n%s", got)
	}
	st.MergeForgeCards([]BoardCard{issue(1, "A", descA), issue(4, "B", "Order: #4")}, ForgeGitHub)
	if got := BuildPickupSummary(st); !strings.Contains(got, "| next=none (milestone order ambiguous) |") {
		t.Fatalf("ambiguous summary:\n%s", got)
	}
	st.MergeForgeCards([]BoardCard{issue(1, "A", descA), issue(4, "B", "After: A\nOrder: #4")}, ForgeGitHub)
	if got := BuildPickupSummary(st); !strings.Contains(got, "| next=#1 |") {
		t.Fatalf("ordered summary:\n%s", got)
	}
	if got := st.ComputeNext().Format(); got != "milestone: A\nnext: #1 issue 1\n" {
		t.Fatalf("Format = %q", got)
	}
}

// spec: harness / Shared computed next issue
func TestGitHubSyncFillsNextFields(t *testing.T) {
	installForgeCLI(t, "gh", `case "$*" in
*"issue list --state open"*comments*) printf '[{"number":2,"title":"two","state":"OPEN","body":"","milestone":{"title":"A","description":"Order: #1 -> #2"},"comments":[{"body":"Depends on: #1"}]}]'; exit 0;;
*"pr list --state open"*) printf '[{"number":9,"title":"p","state":"OPEN","isDraft":true,"headRefName":"claude/x","body":"Closes #1"}]'; exit 0;;
esac
printf '[]'
`)
	cards, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]BoardCard{}
	for _, c := range cards {
		byID[c.ID] = c
	}
	if c := byID["GH-2"]; c.MilestoneDescription != "Order: #1 -> #2" || !reflect.DeepEqual(c.DependsOn, []int{1}) || c.CommentsUnread {
		t.Errorf("issue card = %+v", c)
	}
	if c := byID["GH-PR-9"]; !reflect.DeepEqual(c.Claims, []int{1}) {
		t.Errorf("PR card claims = %v", c.Claims)
	}
}

// spec: harness / Shared computed next issue
func TestGitHubSyncWithoutCommentsMarksDependenciesUnread(t *testing.T) {
	installForgeCLI(t, "gh", `case "$*" in
*"issue list --state open"*comments*) exit 1;;
*"issue list --state open"*) printf '[{"number":2,"title":"two","state":"OPEN","body":"","milestone":{"title":"A","description":"Order: #2"}}]'; exit 0;;
esac
printf '[]'
`)
	cards, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || !cards[0].CommentsUnread {
		t.Fatalf("cards = %+v, want issue #2 marked comments unread", cards)
	}
	if got := computeNext(cards, "github"); got.None != NextDepsUnread {
		t.Fatalf("next = %+v, want %q", got, NextDepsUnread)
	}
}

// gh issue list returns at most an issue's first 100 comments (#472). With 99 the list is whole and its last comment's
// Depends on: line counts; with 100 more may exist, so the issue is unread and next names nothing.
//
// spec: harness / Shared computed next issue
func TestGitHubSyncFullCommentListMarksDependenciesUnread(t *testing.T) {
	for _, tc := range []struct {
		comments   int
		wantUnread bool
		wantNext   string // computeNext's None reason; "" when it names #2
	}{
		{comments: 99, wantUnread: false},
		{comments: 100, wantUnread: true, wantNext: NextDepsUnread},
	} {
		bodies := strings.Repeat(`{"body":"chatter"},`, tc.comments-1) + `{"body":"Depends on: #1"}`
		installForgeCLI(t, "gh", `case "$*" in
*"issue list --state open"*comments*) printf '[{"number":2,"title":"two","state":"OPEN","body":"","milestone":{"title":"A","description":"Order: #2"},"comments":[`+bodies+`]}]'; exit 0;;
esac
printf '[]'
`)
		cards, err := SyncForgeBoard(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"})
		if err != nil {
			t.Fatal(err)
		}
		if len(cards) != 1 || cards[0].CommentsUnread != tc.wantUnread || !reflect.DeepEqual(cards[0].DependsOn, []int{1}) {
			t.Fatalf("%d comments: cards = %+v, want issue #2 unread=%v with DependsOn [1]", tc.comments, cards, tc.wantUnread)
		}
		got := computeNext(cards, "github")
		if got.None != tc.wantNext || (tc.wantNext == "" && got.Number != 2) {
			t.Fatalf("%d comments: next = %+v, want None %q", tc.comments, got, tc.wantNext)
		}
	}
}

// spec: harness / Shared computed next issue
func TestGiteaSyncFillsNextFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.URL.Path == "/api/v1/repos/c360/ateam/issues/2/comments":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"body": "Depends on: #1"}})
			return
		case r.URL.Path == "/api/v1/repos/c360/ateam/issues/3/comments":
			w.WriteHeader(http.StatusInternalServerError)
			return
		case strings.HasSuffix(r.URL.Path, "/issues") && q.Get("state") == "open" && q.Get("page") == "1":
			ms := map[string]any{"title": "A", "description": "Order: #2 -> #3"}
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"number": 2, "title": "two", "state": "open", "comments": 1, "milestone": ms},
				{"number": 3, "title": "three", "state": "open", "comments": 2, "milestone": ms},
			})
			return
		case strings.HasSuffix(r.URL.Path, "/pulls") && q.Get("state") == "open" && q.Get("page") == "1":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"number": 9, "title": "p", "state": "open", "body": "Addresses #3", "head": map[string]any{"ref": "codex/x"}}})
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cards, err := SyncForgeBoard(ctx, t.TempDir(), ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "c360", Repo: "ateam"})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]BoardCard{}
	for _, c := range cards {
		byID[c.ID] = c
	}
	if c := byID["GT-2"]; c.MilestoneDescription != "Order: #2 -> #3" || !reflect.DeepEqual(c.DependsOn, []int{1}) || c.CommentsUnread {
		t.Errorf("issue #2 card = %+v", c)
	}
	if c := byID["GT-3"]; !c.CommentsUnread {
		t.Errorf("issue #3 with a failed comment fetch not marked unread: %+v", c)
	}
	if c := byID["GT-PR-9"]; !reflect.DeepEqual(c.Claims, []int{3}) {
		t.Errorf("PR claims = %v", c.Claims)
	}
}

// spec: harness / Shared computed next issue
func TestGiteaDependencyCommentsArePagedOrMarkedUnread(t *testing.T) {
	// Review of PR #419: a Depends on: line past the first comment page must be read, and a short or failed read
	// must leave the issue unread rather than look dependency-free.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		page := q.Get("page")
		switch {
		case r.URL.Path == "/api/v1/repos/c360/ateam/issues/2/comments" && page == "1":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"body": "a"}, {"body": "b"}})
		case r.URL.Path == "/api/v1/repos/c360/ateam/issues/2/comments" && page == "2":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"body": "Depends on: #1"}})
		case r.URL.Path == "/api/v1/repos/c360/ateam/issues/3/comments" && page == "1":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"body": "a"}})
		case r.URL.Path == "/api/v1/repos/c360/ateam/issues/4/comments" && page == "1":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"body": "a"}})
		case r.URL.Path == "/api/v1/repos/c360/ateam/issues/4/comments" && page == "2":
			w.WriteHeader(http.StatusInternalServerError)
		case strings.HasSuffix(r.URL.Path, "/issues") && q.Get("state") == "open" && page == "1":
			ms := map[string]any{"title": "A", "description": "Order: #2 -> #3 -> #4"}
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"number": 2, "title": "two", "state": "open", "comments": 3, "milestone": ms},
				{"number": 3, "title": "three", "state": "open", "comments": 2, "milestone": ms},
				{"number": 4, "title": "four", "state": "open", "comments": 2, "milestone": ms},
			})
		default:
			_ = json.NewEncoder(w).Encode([]map[string]any{})
		}
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cards, err := SyncForgeBoard(ctx, t.TempDir(), ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "c360", Repo: "ateam"})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]BoardCard{}
	for _, c := range cards {
		byID[c.ID] = c
	}
	if c := byID["GT-2"]; !reflect.DeepEqual(c.DependsOn, []int{1}) || c.CommentsUnread {
		t.Errorf("issue #2 (dependency on page 2) = DependsOn %v unread %v, want [1] false", c.DependsOn, c.CommentsUnread)
	}
	if c := byID["GT-3"]; !c.CommentsUnread {
		t.Errorf("issue #3 (pages ran out before the count) unread = false, want true")
	}
	if c := byID["GT-4"]; !c.CommentsUnread {
		t.Errorf("issue #4 (page 2 failed) unread = false, want true")
	}
}

// TestParseClaimsByRepository: a PR claims an issue named by URL or <owner>/<repo>#n only when it names the PR's own
// repository on the PR's own host; bare #n stays local (#623 D2). Each want is written by hand from that rule.
// Examples suffice over a generated check: the forms are a closed set (bare, short, URL) and each axis that can
// differ (host, scheme, owner, repo, case, subpath, trailing text) has its own row.
//
// spec: harness / Shared computed next issue
func TestParseClaimsByRepository(t *testing.T) {
	const gh = "https://github.com/o/r/pull/9"
	const gitea = "http://gitea.local:3000/o/r/pulls/9"
	for _, tc := range []struct {
		name, body, prURL string
		want              []int
	}{
		{"bare stays local", "Closes #5", gh, []int{5}},
		{"own URL", "Closes https://github.com/o/r/issues/5", gh, []int{5}},
		{"own URL, case and anchor", "fixes HTTPS://GitHub.com/O/R/issues/6#issuecomment-1", gh, []int{6}},
		{"own URL over http", "Closes http://github.com/o/r/issues/7", gh, []int{7}},
		{"own short form", "Resolves o/r#8", gh, []int{8}},
		{"own short form, case", "Closes O/R#8", gh, []int{8}},
		{"other repository URL", "Closes https://github.com/o/other/issues/5", gh, nil},
		{"other owner URL", "Closes https://github.com/x/r/issues/5", gh, nil},
		{"same path, other host", "Closes https://gitea.local:3000/o/r/issues/5", gh, nil},
		{"other short form", "Fixes other/repo#3", gh, nil},
		{"pull URL is not an issue", "Closes https://github.com/o/r/pull/5", gh, nil},
		{"Gitea http URL", "Closes http://gitea.local:3000/o/r/issues/5", gitea, []int{5}},
		{"Gitea URL, other port", "Closes http://gitea.local/o/r/issues/5", gitea, nil},
		{"Gitea short form", "Addresses o/r#4", gitea, []int{4}},
		{"Gitea under a subpath", "Closes https://h.example/git/o/r/issues/2", "https://h.example/git/o/r/pulls/1", []int{2}},
		{"subpath differs", "Closes https://h.example/o/r/issues/2", "https://h.example/git/o/r/pulls/1", nil},
		{"no PR URL keeps only bare", "Closes #1 and closes o/r#2 and closes https://github.com/o/r/issues/3", "", []int{1}},
		{"mixed, deduplicated", "Closes #5, fixes o/r#5 and closes https://github.com/o/r/issues/6", gh, []int{5, 6}},
		// Route-like segments before the endpoint stay part of the repository path (#623 R1, review rows 1-3).
		{"subpath named issues", "Closes https://h.example/issues/2026/o/r/issues/5", "https://h.example/issues/2026/o/r/pulls/9", []int{5}},
		{"owner named pull, URL", "Closes https://h.example/git/pull/r/issues/5", "https://h.example/git/pull/r/pulls/9", []int{5}},
		{"owner named pull, short form", "Closes pull/r#5", "https://h.example/git/pull/r/pulls/9", []int{5}},
		{"GitHub owner named pulls", "Closes https://github.com/pulls/r/issues/5", "https://github.com/pulls/r/pull/9", []int{5}},
		{"repo named issues", "Closes https://github.com/o/issues/issues/5", "https://github.com/o/issues/pull/9", []int{5}},
		{"route-like other repository", "Closes https://h.example/issues/2026/o/x/issues/5", "https://h.example/issues/2026/o/r/pulls/9", nil},
		{"trailing slash and full stop", "Closes https://github.com/o/r/issues/5/.", gh, []int{5}},
	} {
		if got := parseClaims(tc.body, tc.prURL); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: parseClaims(%q, %q) = %v, want %v", tc.name, tc.body, tc.prURL, got, tc.want)
		}
	}
}

// TestEpicLabelledPRStaysPR: a PR labelled type:epic maps to a pr card, so its claim is read and it is never listed
// as an unplaced issue; an issue with the label is still an epic (#623 D1).
//
// spec: harness / Shared computed next issue
func TestEpicLabelledPRStaysPR(t *testing.T) {
	var p, i forgeIssuePayload
	if err := json.Unmarshal([]byte(`{"number":10,"title":"epic pr","state":"open","body":"Closes #1","html_url":"https://github.com/o/r/pull/10","labels":[{"name":"type:epic"}]}`), &p); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"number":2,"title":"epic issue","state":"open","html_url":"https://github.com/o/r/issues/2","labels":[{"name":"type:epic"}]}`), &i); err != nil {
		t.Fatal(err)
	}
	prCard := mapForgeItemToCard(p, true, "github")
	if prCard.Type != "pr" {
		t.Fatalf("epic-labelled PR type = %q, want pr", prCard.Type)
	}
	if got := mapForgeItemToCard(i, false, "github").Type; got != "epic" {
		t.Errorf("epic-labelled issue type = %q, want epic", got)
	}
	res := computeNext([]BoardCard{issue(1, "A", descA), issue(2, "A", descA), prCard}, "github")
	if res.Number != 2 {
		t.Errorf("next = #%d, want #2 (#1 claimed by the epic-labelled PR)", res.Number)
	}
	if !slices.ContainsFunc(res.Skipped, func(s NextSkip) bool { return s.Number == 1 }) {
		t.Errorf("skipped = %+v, want #1 listed as claimed", res.Skipped)
	}
	for _, u := range res.Unplaced {
		if u == 10 {
			t.Errorf("epic-labelled PR #10 listed as unplaced: %+v", res.Unplaced)
		}
	}
}

// TestSubpathClaimSkipsIssue: a Gitea PR under a route-like subpath that closes its issue by URL keeps next from
// handing the issue out (#623 R1): the mapper stores the claim and computeNext skips it.
//
// spec: harness / Shared computed next issue
func TestSubpathClaimSkipsIssue(t *testing.T) {
	var p forgeIssuePayload
	if err := json.Unmarshal([]byte(`{"number":9,"title":"pr","state":"open","body":"Closes https://h.example/issues/2026/o/r/issues/1","html_url":"https://h.example/issues/2026/o/r/pulls/9"}`), &p); err != nil {
		t.Fatal(err)
	}
	prCard := mapForgeItemToCard(p, true, "gitea")
	if !reflect.DeepEqual(prCard.Claims, []int{1}) {
		t.Fatalf("claims = %v, want [1]", prCard.Claims)
	}
	cards := []BoardCard{issue(1, "A", descA, otherForge), issue(2, "A", descA, otherForge), prCard}
	if res := computeNext(cards, "gitea"); res.Number != 2 {
		t.Errorf("next = #%d (%+v), want #2 with #1 claimed", res.Number, res)
	}
}

// TestDependsOnQualified: each want is written by hand from the #784 ruling: #n entries are numbers, any
// <owner>/<repo>#n or issue-URL entry sets qualified and adds no number, own repository included, in either order.
//
// spec: harness / Queue health checks
func TestDependsOnQualified(t *testing.T) {
	for _, tc := range []struct {
		text      string
		want      []int
		qualified bool
	}{
		{"Depends on: C360Studio/semengine#956", nil, true},
		{"Depends on: https://github.com/C360Studio/semengine/issues/956", nil, true},
		{"Depends on: http://gitea.example.test/sub/o/r/issues/3.", nil, true},
		{"Depends on: #5, other/repo#9", []int{5}, true},
		{"Depends on: other/repo#9, #5", []int{5}, true},
		{"**Depends on:** #5, https://github.com/o/r/issues/9, #6", []int{5, 6}, true},
		{"Depends on: C360Studio/ateam#5", nil, true},
		{"Depends on: #5", []int{5}, false},
		{"Depends on: semengine 956", nil, false},
		{"Depends on: https://github.com/o/r/pull/9", nil, false},
		{"This depends on: other/repo#9 in prose", nil, false},
		// #790 R1: a fragment, slash or query ends neither the entry nor the list; a file URL names no issue.
		{"Depends on: https://github.com/o/r/issues/9#issuecomment-123, #5", []int{5}, true},
		{"Depends on: https://github.com/o/r/issues/9/, #5", []int{5}, true},
		{"Depends on: https://github.com/o/r/issues/9?q=1, #5", []int{5}, true},
		{"Depends on: https://github.com/o/r/blob/main/issues/9.md", nil, false},
		{"Depends on: https://github.com/o/r/blob/main/issues/9.md, #5", []int{5}, false},
		{"Depends on: other/repo#9x, #5", []int{5}, false},
		{"Depends on: #5, other/repo#9).", []int{5}, true},
		// #790 R3: a signed number is not an issue number; a route word used as a name still is.
		{"Depends on: https://github.com/o/r/issues/-9, #5", []int{5}, false},
		{"Depends on: https://github.com/team/src/issues/9, #5", []int{5}, true},
		// #790 R2: a numeric file path and a path with no repository are not issues.
		{"Depends on: https://github.com/o/r/blob/main/issues/9", nil, false},
		{"Depends on: https://github.com/o/issues/9", nil, false},
		{"Depends on: https://github.com/o/r/blob/main/issues/9, #5", []int{5}, false},
	} {
		got, q := parseDependsOn("", tc.text)
		if !reflect.DeepEqual(got, tc.want) || q != tc.qualified {
			t.Errorf("parseDependsOn(%q) = %v, %v; want %v, %v", tc.text, got, q, tc.want, tc.qualified)
		}
	}
}

// TestIsIssueURL: each want is decided by hand from the URL's shape on its forge (#790 R2, R3): GitHub issues are
// exactly /<owner>/<repo>/issues/<n>; on the issue's own forge host the mount comes from its own URL and the path
// must match exactly; on another host a route word marks a file view only after an owner and repository. The
// number is ASCII digits only.
//
// spec: harness / Queue health checks
func TestIsIssueURL(t *testing.T) {
	const ownSub = "https://gitea.example.test/sub/me/mine/issues/1"
	for _, tc := range []struct {
		url, own string
		want     bool
	}{
		{"https://github.com/o/r/issues/9", "", true},
		{"https://GitHub.com/o/r/issues/9/", "", true},
		{"https://github.com/o/r/issues/9?q=1#issuecomment-2", "", true},
		{"http://www.github.com/o/r/issues/9", "", true},
		{"https://github.com/team/src/issues/9", "", true},
		{"https://github.com/tree/r/issues/9", "", true},
		{"https://github.com/o/raw/issues/9", "", true},
		{"https://github.com/wiki/issues/issues/9", "", true},
		{"https://github.com/o/r/issues/007", "", true},
		{"https://gitea.example.test/o/r/issues/3", "", true},
		{"https://gitea.example.test/o/raw/issues/9", "", true},
		{"https://gitea.example.test/tree/r/issues/9", "", true},
		{"https://gitea.example.test/wiki/o/r/issues/3", "", true},
		{"https://gitea.example.test/sub/o/r/issues/3", "", true},
		{"https://ghe.example.test/deep/sub/o/r/issues/3/#c", "", true},
		{"https://gitea.example.test/sub/o/raw/issues/9", ownSub, true},
		{"https://gitea.example.test/sub/src/tree/issues/9", ownSub, true},
		{"https://GITEA.example.test/Sub/o/r/issues/9", ownSub, true},
		{"https://gitea.example.test/wiki/o/r/issues/3", "https://gitea.example.test/wiki/me/mine/issues/1", true},
		{"https://gitea.example.test/o/raw/issues/9", "https://gitea.example.test/me/mine/issues/1", true},
		{"https://gitea.example.test/o/r/issues/9", "not a url \x7f", true},
		{"https://github.com/o/r/issues/-9", "", false},
		{"https://github.com/o/r/issues/+9", "", false},
		{"https://gitea.example.test/o/r/issues/+9", "", false},
		{"https://gitea.example.test/sub/o/r/issues/-9", ownSub, false},
		{"https://github.com/o/r/issues/9a", "", false},
		{"https://github.com/o/r/issues/٩", "", false},
		{"https://github.com/o/r/blob/main/issues/9", "", false},
		{"https://github.com/o/issues/9", "", false},
		{"https://github.com/sub/o/r/issues/9", "", false},
		{"https://github.com/o/r/tree/main/issues/9", "", false},
		{"https://github.com/o/r/blob/main/issues/9.md", "", false},
		{"https://github.com/o/r/pull/9", "", false},
		{"https://github.com/o/r/issues/new", "", false},
		{"https://github.com/o/r/issues", "", false},
		{"https://gitea.example.test/o/r/src/branch/main/issues/9", "", false},
		{"https://gitea.example.test/o/r/raw/branch/main/issues/9", "", false},
		{"https://gitea.example.test/o/r/media/branch/main/issues/9", "", false},
		{"https://gitea.example.test/o/r/src/commit/abc/issues/9", "", false},
		{"https://gitea.example.test/o/r/blame/branch/main/issues/9", "", false},
		{"https://gitea.example.test/o/r/issues/issues/9", "", false},
		{"https://gitea.example.test/sub/o/r/src/branch/main/issues/9", ownSub, false},
		{"https://gitea.example.test/o/r/issues/9", ownSub, false},
		{"https://gitea.example.test/other/o/r/issues/9", ownSub, false},
		{"https://gitea.example.test/o/r/pulls/9", "", false},
		{"https://gitlab.example.test/g/p/-/blob/main/issues/9", "", false},
		{"https://gitea.example.test//r/issues/9", "", false},
		{"https://gitea.example.test/r/issues/9", "", false},
		{"ftp://github.com/o/r/issues/9", "", false},
		{"https:///o/r/issues/9", "", false},
	} {
		if got := isIssueURL(tc.url, tc.own); got != tc.want {
			t.Errorf("isIssueURL(%q, %q) = %v; want %v", tc.url, tc.own, got, tc.want)
		}
	}
}

// TestIssueURLQueueOutcomes: a status:blocked issue naming only the URL gets Q2 exactly when the URL is not an issue
// page, and a URL clears Q2 exactly as its <owner>/<repo>#n shorthand does (#790 R3 ruling, comment 7628587020).
//
// spec: harness / Queue health checks
func TestIssueURLQueueOutcomes(t *testing.T) {
	calm := &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", OpenIssues: 1}}}
	findings := func(forge, own, body string) []QueueFinding {
		c := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", HTMLURL: own, Body: body}, false, forge)
		c.Milestone, c.MilestoneDescription, c.Labels = "A", "Order: #1", []string{"status:blocked"}
		return computeQueue([]BoardCard{c}, forge, calm, 15).Findings
	}
	const ghOwn = "https://github.com/me/mine/issues/1"
	const gtOwn = "https://gitea.example.test/me/mine/issues/1"
	for _, tc := range []struct {
		forge, own, url, shorthand string
	}{
		{"github", ghOwn, "https://github.com/team/src/issues/9", "team/src#9"},
		{"github", ghOwn, "https://github.com/tree/r/issues/9", "tree/r#9"},
		{"gitea", gtOwn, "https://github.com/team/src/issues/9", "team/src#9"},
		{"gitea", gtOwn, "https://gitea.example.test/o/raw/issues/9", "o/raw#9"},
		{"gitea", "https://gitea.example.test/wiki/me/mine/issues/1", "https://gitea.example.test/wiki/o/r/issues/3", "o/r#3"},
		{"gitea", gtOwn, "https://other.example.test/wiki/o/r/issues/3", "o/r#3"},
		{"github", ghOwn, "https://upstream.example.test/o/raw/issues/9", "o/raw#9"},
	} {
		if got := findings(tc.forge, tc.own, "Depends on: "+tc.shorthand); len(got) != 0 {
			t.Errorf("shorthand %s: findings = %+v; want none", tc.shorthand, got)
		}
		if got := findings(tc.forge, tc.own, "Depends on: "+tc.url); len(got) != 0 {
			t.Errorf("%s: findings = %+v; want none, as its shorthand %s", tc.url, got, tc.shorthand)
		}
	}
	for _, tc := range []struct{ forge, own, url string }{
		{"github", ghOwn, "https://github.com/o/r/issues/-9"},
		{"github", ghOwn, "https://github.com/o/r/issues/+9"},
		{"gitea", gtOwn, "https://gitea.example.test/o/r/issues/+9"},
		{"github", ghOwn, "https://github.com/o/r/blob/main/issues/9"},
		{"github", ghOwn, "https://github.com/o/issues/9"},
		{"gitea", gtOwn, "https://gitea.example.test/o/r/src/branch/main/issues/9"},
		{"github", ghOwn, "https://upstream.example.test/o/r/src/branch/main/issues/9"},
	} {
		if got := findings(tc.forge, tc.own, "Depends on: "+tc.url); len(got) != 1 || got[0].Rule != "Q2" {
			t.Errorf("%s: findings = %+v; want one Q2", tc.url, got)
		}
	}
}

// TestQualifiedDependsOnAtSync: sync reads a qualified line from a body or a comment into DependsOnElsewhere and
// keeps bare #n in DependsOn; a qualified name of this repository on an unlabelled issue leaves next's choice as it
// was, naming the issue while #5 is open (#784 ruling).
//
// spec: harness / Queue health checks
func TestQualifiedDependsOnAtSync(t *testing.T) {
	fromBody := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: "Depends on: C360Studio/semengine#956"}, false, "github")
	if !fromBody.DependsOnElsewhere || fromBody.DependsOn != nil {
		t.Errorf("body: elsewhere %v, depends %v; want true, []", fromBody.DependsOnElsewhere, fromBody.DependsOn)
	}
	fromComment := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: "Depends on: #4",
		CommentBodies: []string{"Depends on: https://github.com/C360Studio/semengine/issues/956"}}, false, "github")
	if !fromComment.DependsOnElsewhere || !reflect.DeepEqual(fromComment.DependsOn, []int{4}) {
		t.Errorf("comment: elsewhere %v, depends %v; want true, [4]", fromComment.DependsOnElsewhere, fromComment.DependsOn)
	}
	// #790 R1: the bare #5 after a URL entry still schedules: #1 waits on open #5, so next names #5.
	for _, body := range []string{
		"Depends on: https://github.com/o/r/issues/9#issuecomment-123, #5",
		"Depends on: https://github.com/o/r/issues/9/, #5",
		"Depends on: https://github.com/o/r/issues/9?q=1, #5",
	} {
		c := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: body}, false, "github")
		c.Forge, c.Milestone, c.MilestoneDescription = "github", "A", "Order: #1 -> #5"
		if got := computeNext([]BoardCard{c, issue(5, "A", "Order: #1 -> #5")}, "github"); got.Number != 5 {
			t.Errorf("%q: next = #%d (%s); want #5", body, got.Number, got.None)
		}
	}
	gitea := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "open",
		CommentBodies: []string{"Depends on: https://gitea.example.test/o/r/issues/9#issuecomment-4, #5"}}, false, "gitea")
	if !gitea.DependsOnElsewhere || !reflect.DeepEqual(gitea.DependsOn, []int{5}) {
		t.Errorf("gitea comment: elsewhere %v, depends %v; want true, [5]", gitea.DependsOnElsewhere, gitea.DependsOn)
	}
	// #790 R1, R2: a URL that is not an issue page is no blocker, so a blocked issue naming only one still gets Q2.
	calm := &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", OpenIssues: 1}}}
	for _, u := range []string{
		"https://github.com/o/r/blob/main/issues/9.md",
		"https://github.com/o/r/blob/main/issues/9",
		"https://github.com/o/issues/9",
		"https://gitea.example.test/o/r/src/branch/main/issues/9",
	} {
		file := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: "Depends on: " + u}, false, "github")
		file.Forge, file.Milestone, file.MilestoneDescription, file.Labels = "github", "A", "Order: #1", []string{"status:blocked"}
		if got := computeQueue([]BoardCard{file}, "github", calm, 15).Findings; len(got) != 1 || got[0].Rule != "Q2" {
			t.Errorf("%s: findings = %+v; want one Q2", u, got)
		}
	}
	own := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: "Depends on: C360Studio/ateam#5"}, false, "github")
	own.Forge, own.Milestone, own.MilestoneDescription = "github", "A", "Order: #1 -> #5"
	if got := computeNext([]BoardCard{own, issue(5, "A", "Order: #1 -> #5")}, "github"); got.Number != 1 {
		t.Errorf("next with an own-repository qualified blocker = #%d (%s); want #1", got.Number, got.None)
	}
}
