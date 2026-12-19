package state

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"regexp"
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
	if got, _ := parseDependsOn("body without one", "Depends on: #418 (shared next). Related: #411.", "- **Depends on:** #5, #6"); !reflect.DeepEqual(got, []int{418, 5, 6}) {
		t.Errorf("Depends on: = %v, want [418 5 6]", got)
	}
	if got, _ := parseDependsOn("This depends on: #3 in prose"); got != nil {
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
		depends, _ := parseDependsOn(emph + "Depends on:" + emph + " #5, #6")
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

// TestDependsOnQualified: each want is written by hand from the approved design D1 (a) and D2 (a): #n entries are
// numbers, an <owner>/<repo>#n entry sets qualified and adds no number, own repository included, in either order;
// either entry ends at its digits and any text after them ends the list, as #5x did before #784; a pasted link is no
// entry, so the list ends before it.
//
// spec: harness / Queue health checks
func TestDependsOnQualified(t *testing.T) {
	for _, tc := range []struct {
		text      string
		want      []int
		qualified bool
	}{
		{"Depends on: C360Studio/semengine#956", nil, true},
		{"Depends on: #5, other/repo#9", []int{5}, true},
		{"Depends on: other/repo#9, #5", []int{5}, true},
		{"**Depends on:** #5, a.b/c-d#9, #6", []int{5, 6}, true},
		{"Depends on: C360Studio/ateam#5", nil, true},
		{"Depends on: #5, other/repo#9).", []int{5}, true},
		{"Depends on: other/repo#9x, #5", nil, true},
		// D2 (a): the round-5 inputs, emphasis and punctuation right after the digits, and a second line.
		{"Depends on: o/r#9x, #5", nil, true},
		{"Depends on: #4, o/r#9.txt, #5", []int{4}, true},
		{"_Depends on: o/r#9_", nil, true},
		{"**Depends on: o/r#9**", nil, true},
		{"Depends on: o/r#9/", nil, true},
		{`Depends on: o/r#9"`, nil, true},
		{"Depends on: o/r#9's fix", nil, true},
		{"Depends on: o/r#9| next", nil, true},
		{"Depends on: o/r#9;#5", nil, true},
		{"Depends on: o/r#9-beta", nil, true},
		{"Depends on: o/r#9., #5", nil, true},
		{"Depends on: o/r#9\nDepends on: #4, o/r#9x, #5", []int{4}, true},
		{"Depends on: #5x, #6", []int{5}, false},
		{"Depends on: #5", []int{5}, false},
		{"Depends on: semengine 956", nil, false},
		{"This depends on: other/repo#9 in prose", nil, false},
		// D1 (a): a link is not read; the list ends before it, so a #n after it is not read either, as on base.
		{"Depends on: https://github.com/C360Studio/semengine/issues/956", nil, false},
		{"Depends on: https://github.com/o/r/issues/9#issuecomment-123, #5", nil, false},
		{"Depends on: #5, https://github.com/o/r/issues/9, #6", []int{5}, false},
		{"Depends on: https://github.com/o/r/blob/main/issues/9", nil, false},
	} {
		got, q := parseDependsOn(tc.text)
		if !reflect.DeepEqual(got, tc.want) || q != tc.qualified {
			t.Errorf("parseDependsOn(%q) = %v, %v; want %v, %v", tc.text, got, q, tc.want, tc.qualified)
		}
	}
}

// baseDependsLineRE is the Depends on: pattern before #784 (9a54a5c internal/state/next.go:60), kept as the
// reference model for the laws in FuzzDependsOnBase (design D1 (a)).
var baseDependsLineRE = regexp.MustCompile(`(?im)^[\s>*_-]*depends on` + labelTail + `(#\d+(?:\s*,\s*#\d+)*)`)

func baseDependsOn(text string) []int {
	var out []int
	for _, m := range baseDependsLineRE.FindAllStringSubmatch(text, -1) {
		for _, n := range issueRefs(m[1]) {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out
}

// dependsOnBaseSeeds holds every link of review rounds 1-4 and the round-limit read's probe list, each alone and
// before #5, with shorthand and plain lines on both sides of L1's precondition.
var dependsOnBaseSeeds = func() []string {
	links := []string{
		"https://github.com/C360Studio/semengine/issues/956",
		"https://github.com/o/r/issues/9#issuecomment-123",
		"https://github.com/o/r/issues/9/",
		"https://github.com/o/r/issues/9?q=1",
		"https://github.com/o/r/blob/main/issues/9.md",
		"https://github.com/o/r/blob/main/issues/9",
		"https://github.com/o/issues/9",
		"https://github.com/team/src/issues/9",
		"https://github.com/o/r/issues/-9",
		"https://github.com/o/r/issues/+9",
		"https://forge.example/sub/team/raw/issues/9",
		"https://github.com:443/sub/o/r/issues/9",
		"https://raw.githubusercontent.com/o/r/main/issues/9",
		"https://example.com/blog/2026/issues/9",
		"https://api.github.com/repos/o/r/issues/9",
		"https://github.com./sub/o/r/issues/9",
		"https://gitea.example.test:443/o/r/x/y/issues/9",
	}
	seeds := []string{"Depends on: #5", "Depends on: #5, #6", "- **Depends on:** #1, #2", "Depends on: o/r#9, #5",
		"Depends on: #5, o/r#9", "Depends on: o/r#9x, #5", "Depends on: #5\nDepends on: o/r#7, #8", "no line here",
		"Depends on: #4, o/r#9.txt, #5", "Depends on: #4., #5", "Depends on: o/r#9., #5", "Depends on: #5x, #6",
		"_Depends on: #5_", "Depends on: o/r#9\nDepends on: #4, o/r#9x, #5"}
	for _, l := range links {
		seeds = append(seeds, "Depends on: "+l, "Depends on: "+l+", #5", "Depends on: #5, "+l)
	}
	return seeds
}()

// FuzzDependsOnBase holds parseDependsOn to the pattern before #784 (design D1 (a), D2 (a)): L1, when no line is
// flagged as naming a blocker elsewhere, the numbers equal base's; L2, any text gives every number base gives. L1
// reads the parser's own flag, so it needs no second definition of an entry (round-limit read 2).
//
// spec: harness / Queue health checks
func FuzzDependsOnBase(f *testing.F) {
	for _, s := range dependsOnBaseSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		base := baseDependsOn(text)
		got, qualified := parseDependsOn(text)
		for _, n := range base {
			if !slices.Contains(got, n) {
				t.Fatalf("L2: parseDependsOn(%q) = %v lost #%d of base %v", text, got, n, base)
			}
		}
		if !qualified && !reflect.DeepEqual(got, base) {
			t.Fatalf("L1: parseDependsOn(%q) = %v; base %v", text, got, base)
		}
	})
}

// TestDependsOnBaseSeedsReachBothLaws: the seeds activate each law with a number to compare, so neither holds only
// vacuously: an unflagged seed with a base number (L1), and a flagged one with a base number (L2 beside a blocker
// elsewhere).
//
// spec: harness / Queue health checks
func TestDependsOnBaseSeedsReachBothLaws(t *testing.T) {
	var l1, l2 bool
	for _, s := range dependsOnBaseSeeds {
		if len(baseDependsOn(s)) == 0 {
			continue
		}
		if _, qualified := parseDependsOn(s); qualified {
			l2 = true
		} else {
			l1 = true
		}
	}
	if !l1 || !l2 {
		t.Fatalf("seeds reach L1 %v, L2 beside a blocker elsewhere %v; want both", l1, l2)
	}
}

// TestQualifiedDependsOnAtSync: sync reads a qualified line from a body or a comment into DependsOnElsewhere and
// keeps bare #n in DependsOn on both forges; a qualified name of this repository on an unlabelled issue leaves next's
// choice as it was, naming the issue while #5 is open (#784 ruling); a pasted link keeps Q2 as before #784 and a
// shorthand clears it (design D1 (a)).
//
// spec: harness / Queue health checks
func TestQualifiedDependsOnAtSync(t *testing.T) {
	fromBody := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: "Depends on: C360Studio/semengine#956"}, false, "github")
	if !fromBody.DependsOnElsewhere || fromBody.DependsOn != nil {
		t.Errorf("body: elsewhere %v, depends %v; want true, []", fromBody.DependsOnElsewhere, fromBody.DependsOn)
	}
	fromComment := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: "Depends on: #4",
		CommentBodies: []string{"Depends on: C360Studio/semengine#956"}}, false, "github")
	if !fromComment.DependsOnElsewhere || !reflect.DeepEqual(fromComment.DependsOn, []int{4}) {
		t.Errorf("comment: elsewhere %v, depends %v; want true, [4]", fromComment.DependsOnElsewhere, fromComment.DependsOn)
	}
	gitea := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "open",
		CommentBodies: []string{"Depends on: o/r#9, #5"}}, false, "gitea")
	if !gitea.DependsOnElsewhere || !reflect.DeepEqual(gitea.DependsOn, []int{5}) {
		t.Errorf("gitea comment: elsewhere %v, depends %v; want true, [5]", gitea.DependsOnElsewhere, gitea.DependsOn)
	}
	link := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN",
		Body: "Depends on: https://github.com/o/r/issues/9#issuecomment-123, #5"}, false, "github")
	if link.DependsOnElsewhere || link.DependsOn != nil {
		t.Errorf("link before #5: elsewhere %v, depends %v; want false, [] as before #784", link.DependsOnElsewhere, link.DependsOn)
	}
	calm := &MilestoneSnapshot{Items: []MilestoneCount{{Title: "A", OpenIssues: 1}}}
	findings := func(forge, body string) []QueueFinding {
		c := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: body}, false, forge)
		c.Milestone, c.MilestoneDescription, c.Labels = "A", "Order: #1", []string{"status:blocked"}
		return computeQueue([]BoardCard{c}, forge, calm, 15).Findings
	}
	for _, forge := range []string{"github", "gitea"} {
		for _, body := range []string{
			"Depends on: https://github.com/C360Studio/semengine/issues/956",
			"Depends on: https://gitea.example.test/o/r/issues/9",
			"Depends on: https://github.com/o/r/blob/main/issues/9",
		} {
			if got := findings(forge, body); len(got) != 1 || got[0].Rule != "Q2" {
				t.Errorf("%s %q: findings = %+v; want one Q2, as before #784", forge, body, got)
			}
		}
		if got := findings(forge, "Depends on: C360Studio/semengine#956"); len(got) != 0 {
			t.Errorf("%s shorthand: findings = %+v; want none", forge, got)
		}
	}
	own := mapForgeItemToCard(forgeIssuePayload{Number: 1, Title: "t", State: "OPEN", Body: "Depends on: C360Studio/ateam#5"}, false, "github")
	own.Forge, own.Milestone, own.MilestoneDescription = "github", "A", "Order: #1 -> #5"
	if got := computeNext([]BoardCard{own, issue(5, "A", "Order: #1 -> #5")}, "github"); got.Number != 1 {
		t.Errorf("next with an own-repository qualified blocker = #%d (%s); want #1", got.Number, got.None)
	}
}

// milestone39 is milestone 39's description as it read on 2026-12-11, abridged only in its prose: the owner's quoted
// words carry the older `Order: #778 -> #779` inside a paragraph, below the current line (#789).
const milestone39 = "Order: #778 -> #779 -> #784 -> #782 -> #789\nAfter: v0.6.2 Board UX\n\n" +
	"Fix two state and queue defects reported from SemEngine on 2026-12-10. Owner decision 2026-12-10, in the owner's words: " +
	"\"Create v0.6.3 State and queue correctness, Order: #778 -> #779, After: v0.6.2 Board UX.\"\n\n" +
	"Sequence written by claude 2026-12-11 on the owner's approval."

// milestone34 is milestone 34's description as it read on 2026-12-11: three log lines start with After: (#789 D3).
const milestone34 = "Manually qualify a paired SWE-Bench Pro V2 evaluation.\n\nOrder: #643 -> #644\n" +
	"After: v0.6.5 Review convergence and model routing\n\nSequence written by codex 2026-12-05 on the owner's approval.\n" +
	"After: line moved to v0.6.1 by claude 2026-12-09; owner, in the owner's words: \"keep it but move it behind our hardening.\"\n" +
	"After: line moved to v0.6.2 Board UX by claude 2026-12-09 on the owner's approval.\n" +
	"After: line moved to v0.6.5 Review convergence and model routing by claude 2026-12-11 on the owner's approval."

// TestCountedOrderLine: which Order: line counts when a description has several (#789). Wrong behaviour caught: the
// first match anywhere wins, so a quoted or prose-quoted older order is followed.
//
// spec: harness / Shared computed next issue
func TestCountedOrderLine(t *testing.T) {
	for _, tc := range []struct {
		name, desc string
		want       []int
		ok         bool
	}{
		{"#789 reproduction: a > quote above the current line", "> Order: #1 -> #2\nOrder: #2 -> #1", []int{2, 1}, true},
		{"indented > quote", "  > **Order:** #1 -> #2\n- Order: #2 -> #1", []int{2, 1}, true},
		{"milestone 39: the owner's quoted older order sits in prose", milestone39, []int{778, 779, 784, 782, 789}, true},
		{"prose quote above the current line", "Was \"Order: #3 -> #4\".\nOrder: #3 -> #4 -> #5", []int{3, 4, 5}, true},
		{"prose order counts with no line-leading one", "Optional work. Order: #418 -> #416\n> Order: #1", []int{418, 416}, true},
		{"only a quote: no order", "> Order: #1 -> #2", nil, false},
		{"two line-leading orders differ: refused", "Order: #1 -> #2\nOrder: #2 -> #1", nil, false},
		{"two prose orders differ: refused", "First. Order: #1 -> #2\nThen. Order: #2 -> #1", nil, false},
		{"the same order twice is no conflict", "Order: #1 -> #2\n**Order:** #1 → #2", []int{1, 2}, true},
		{"a lossy counted line refuses", "Order: #1 -> #2\nOrder: #1 > #2", nil, false},
		{"a lossy prose line is ignored beside a line-leading one", "Order: #1 -> #2\nOld: Order: #1 > #2", []int{1, 2}, true},
		{"a lossy quoted line is ignored", "> Order: #1 > #2\nOrder: #1 -> #2", []int{1, 2}, true},
	} {
		got, ok := parseOrder(tc.desc)
		if ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: parseOrder = %v, %v; want %v, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// spec: harness / Shared computed next issue
func TestConflictingOrderLeavesNoOrder(t *testing.T) {
	cards := []BoardCard{issue(1, "A", "Order: #1 -> #2\nOrder: #2 -> #1"), issue(2, "A", "Order: #1 -> #2\nOrder: #2 -> #1")}
	want := NextResult{None: NextNoOrdered, NoOrder: []string{"A"}}
	if got := computeNext(cards, "github"); !reflect.DeepEqual(got, want) {
		t.Errorf("conflicting orders: %+v, want %+v", got, want)
	}
	cards = []BoardCard{issue(1, "A", "> Order: #1 -> #2\nOrder: #2 -> #1"), issue(2, "A", "> Order: #1 -> #2\nOrder: #2 -> #1")}
	if got := computeNext(cards, "github"); got.Number != 2 {
		t.Errorf("#789 reproduction: next %+v, want #2", got)
	}
}

// TestCountedAfterLine: a > quoted After: line is not the current one, and the first remaining line still wins, so
// milestone 34's log lines do not move it (#789 D3).
//
// spec: harness / Queue health checks
func TestCountedAfterLine(t *testing.T) {
	if got := parseAfter("> After: Old title\nAfter: v1 Title"); got != "v1 Title" {
		t.Errorf("quoted After: above the current line: %q, want v1 Title", got)
	}
	if got := parseAfter("> After: Old title"); got != "" {
		t.Errorf("only a quoted After: line: %q, want none", got)
	}
	if got := parseAfter(milestone34); got != "v0.6.5 Review convergence and model routing" {
		t.Errorf("milestone 34: %q", got)
	}
	if got := parseAfter(milestone39); got != "v0.6.2 Board UX" {
		t.Errorf("milestone 39: %q", got)
	}
}

// TestReviewRound1Lines: the three cases PR #792's first review found (comment 7631894223). Wrong behaviours caught: an
// empty After: takes the next line's quoted title; a > quote after a list marker counts; a lossy line hides a conflict
// from Q8 (queue side in TestComputeQueueRules).
//
// spec: harness / Shared computed next issue
func TestReviewRound1Lines(t *testing.T) {
	for _, tc := range []struct{ desc, want string }{
		{"After:\n> After: Old\nAfter: A", "A"},
		{"After:   \nAfter: A", "A"},
		{"**After:**\n\nAfter: A", "A"},
		{"- > After: Old\nAfter: A", "A"},
	} {
		if got := parseAfter(tc.desc); got != tc.want {
			t.Errorf("parseAfter(%q) = %q, want %q", tc.desc, got, tc.want)
		}
		if got := afterTitles(tc.desc); !reflect.DeepEqual(got, []string{tc.want}) {
			t.Errorf("afterTitles(%q) = %q, want [%q]", tc.desc, got, tc.want)
		}
	}
	for _, tc := range []struct {
		name, desc string
		want       []int
		ok         bool
	}{
		{"quote after a - marker only", "- > Order: #1", nil, false},
		{"quote after a * marker, emphasised", "* > **Order:** #1", nil, false},
		{"quoted list item beside a prose fallback", "- > Order: #1\nOld plan. Order: #2", []int{2}, true},
		{"quoted list item beside a current line", "* > Order: #1 -> #2\n- Order: #2 -> #1", []int{2, 1}, true},
		{"lossy third line refuses at the leading rank", "Order: #1\nOrder: #2\nOrder: #3 > #4", nil, false},
		{"lossy line beside identical lists refuses", "Order: #1 -> #2\nOrder: #1 -> #2\nOrder: #3 > #4", nil, false},
		{"lossy prose line refuses at the prose rank", "A. Order: #1\nB. Order: #3 > #4", nil, false},
	} {
		got, ok := parseOrder(tc.desc)
		if ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: parseOrder = %v, %v; want %v, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// TestAfterTitleKeepsLeadingPunctuation: review round 2 on PR #792 (comment 7632193753). Wrong behaviour caught: the
// title's own leading _ or * is trimmed as if it were label emphasis, so After: _Alpha names Alpha.
//
// spec: harness / Shared computed next issue
func TestAfterTitleKeepsLeadingPunctuation(t *testing.T) {
	for _, title := range []string{"_Alpha", "*Alpha", "*_Alpha", "__"} {
		if got := parseAfter("After: " + title); got != title {
			t.Errorf("parseAfter(After: %s) = %q", title, got)
		}
		cards := []BoardCard{issue(1, title, "Order: #1"), issue(2, "B", "Order: #2\nAfter: "+title)}
		if got := computeNext(cards, "github"); got.Number != 1 || got.Milestone != title || got.None != "" {
			t.Errorf("title %q: next = %+v, want #1 from it", title, got)
		}
	}
	for _, tc := range []struct{ desc, want string }{
		{"**After:** _Alpha", "_Alpha"},
		{"_After:_ *Alpha", "*Alpha"},
		{"**After:**", ""},
		{"_After:_  ", ""},
	} {
		if got := parseAfter(tc.desc); got != tc.want {
			t.Errorf("parseAfter(%q) = %q, want %q", tc.desc, got, tc.want)
		}
	}
}

// spec: harness / Milestone progress beside the next issue
func TestFormatMilestones(t *testing.T) {
	gh := ForgeConfig{Provider: ForgeGitHub}
	for _, tc := range []struct {
		name string
		snap map[ForgeProvider]*MilestoneSnapshot
		want string
	}{
		{"never read", nil, "milestones: unavailable (not read)\n"},
		{"only another forge read", map[ForgeProvider]*MilestoneSnapshot{ForgeGitea: {Items: []MilestoneCount{{Title: "A"}}}}, "milestones: unavailable (not read)\n"},
		{"failed read", map[ForgeProvider]*MilestoneSnapshot{ForgeGitHub: {Unavailable: "gh CLI not found"}}, "milestones: unavailable (gh CLI not found)\n"},
		{"none open", map[ForgeProvider]*MilestoneSnapshot{ForgeGitHub: {Items: []MilestoneCount{}, Closed: []string{"v0"}}}, "milestones: none open\n"},
		{"open", map[ForgeProvider]*MilestoneSnapshot{ForgeGitHub: {Items: []MilestoneCount{{Title: "B é"}, {Title: "A", OpenIssues: 3, ClosedIssues: 1}}}},
			"milestones:\n  A    █████░░░░░░░░░░░░░░░  1 of 4 closed\n  B é  ░░░░░░░░░░░░░░░░░░░░  0 of 0 closed\n"},
	} {
		st := &State{Forge: gh, ForgeMilestones: tc.snap, BoardSyncedAt: time.Now()}
		if got := st.FormatMilestones(); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Every field of the two reports that a forge fills, with the three controls a title can carry.
//
// spec: harness / Milestone progress beside the next issue
func TestNextReportEscapesForgeText(t *testing.T) {
	const raw, esc = "a\n\r\x1b\u2028é", `a\n\r\x1b\u2028é`
	res := NextResult{Milestone: raw, Number: 1, Title: raw, Skipped: []NextSkip{{Number: 2, Reason: raw}}, NoOrder: []string{raw}}
	if got, want := res.Format(), "milestone: "+esc+"\nnext: #1 "+esc+"\nskipped: #2 "+esc+"\nno order: "+esc+"\n"; got != want {
		t.Errorf("Format = %q, want %q", got, want)
	}
	if got, want := (NextResult{None: raw}).Format(), "next: none ("+esc+")\n"; got != want {
		t.Errorf("Format = %q, want %q", got, want)
	}
	st := &State{Forge: ForgeConfig{Provider: ForgeGitHub}, BoardSyncedAt: time.Now()}
	st.SetForgeMilestones(ForgeGitHub, []MilestoneCount{{Title: "A\nB"}, {Title: "longer"}}, nil)
	if got, want := st.FormatMilestones(), "milestones:\n  A\\nB    ░░░░░░░░░░░░░░░░░░░░  0 of 0 closed\n  longer  ░░░░░░░░░░░░░░░░░░░░  0 of 0 closed\n"; got != want {
		t.Errorf("titles = %q, want %q", got, want)
	}
	st.ForgeMilestones[ForgeGitHub] = &MilestoneSnapshot{Unavailable: raw}
	if got, want := st.FormatMilestones(), "milestones: unavailable ("+esc+")\n"; got != want {
		t.Errorf("reason = %q, want %q", got, want)
	}
}

// The gh stub swaps in a state file naming another repository while it answers the old repository's milestones read,
// the last call of a sync, so the target always changes between the fetch and the publish.
//
// spec: harness / Milestone progress beside the next issue
func TestForgeReadDroppedWhenTargetChanges(t *testing.T) {
	ctx := context.Background()
	repo := func(name string) ForgeConfig {
		return ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com", Owner: "o", Repo: name}
	}
	for _, tc := range []struct {
		name string
		sync func(root string) error
	}{
		{"best effort", func(root string) error {
			st, err := RefreshWithBestEffortSync(ctx, root, 30*time.Second)
			if err != nil {
				return err
			}
			if got := st.FormatMilestones(); got != "milestones: unavailable (not read)\n" {
				t.Errorf("first answer = %q", got)
			}
			return errors.New(st.BoardSyncError)
		}},
		{"explicit", func(root string) error { _, err := Sync(ctx, root, ForgeGitHub); return err }},
		{"refresh with sync", func(root string) error { _, err := Refresh(ctx, root, true); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, next := t.TempDir(), t.TempDir()
			for dir, name := range map[string]string{root: "old", next: "new"} {
				cfg := repo(name)
				if err := Save(dir, &State{Mode: ModeOn, Forge: cfg, Forges: []ForgeConfig{cfg}, ForgesConfigured: true}); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("OLD_STATE", filepath.Join(root, ".ateam", "state.json"))
			t.Setenv("NEW_STATE", filepath.Join(next, ".ateam", "state.json"))
			installForgeCLI(t, "gh", `case "$*" in
*repos/o/old/milestones*) cp "$NEW_STATE" "$OLD_STATE"; printf '{"title":"Only old","state":"open","open_issues":1,"closed_issues":1}'; exit 0;;
*repos/o/new/milestones*) printf '{"title":"Only new","state":"open","open_issues":3,"closed_issues":1}'; exit 0;;
*"issue list"*o/old*) printf '[{"number":7,"title":"old issue","state":"OPEN","body":""}]'; exit 0;;
esac
printf '[]'
`)
			if err := tc.sync(root); err == nil || !strings.Contains(err.Error(), "changed while o/old was being read") {
				t.Fatalf("sync error = %v, want the dropped read named", err)
			}
			st, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if st.Forge.Repo != "new" || len(st.Cards) != 0 || st.ForgeMilestones[ForgeGitHub] != nil || !st.SyncedAtFor(st.Forge).IsZero() {
				t.Fatalf("after the dropped read: forge %+v, cards %+v, milestones %+v, synced %v; want nothing of o/old and o/new unsynced",
					st.Forge, st.Cards, st.ForgeMilestones, st.SyncedAtFor(st.Forge))
			}
			// The new target is still due, so the next call reads it.
			st, err = RefreshWithBestEffortSync(ctx, root, 30*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := st.FormatMilestones(), "milestones:\n  Only new  █████░░░░░░░░░░░░░░░  1 of 4 closed\n"; got != want || st.BoardSyncError != "" {
				t.Fatalf("next call = %q (sync error %q), want %q", got, st.BoardSyncError, want)
			}
		})
	}
}

// spec: harness / Milestone progress beside the next issue
func TestPublishForgeReadTargets(t *testing.T) {
	named := ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}
	full := ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com", Owner: "O", Repo: "r"}
	gitea := ForgeConfig{Provider: ForgeGitea, BaseURL: "https://gitea.example.test", Owner: "o", Repo: "r"}
	for _, tc := range []struct {
		name         string
		current, cfg ForgeConfig
		ok           bool
		unconfigured bool
	}{
		{"blank and filled API address", named, full, true, false},
		{"no repository named, as gh reads the checkout", ForgeConfig{Provider: ForgeGitHub}, ForgeConfig{Provider: ForgeGitHub, BaseURL: "https://api.github.com"}, true, false},
		{"a repository named since", named, ForgeConfig{Provider: ForgeGitHub}, false, false},
		{"another server", gitea, ForgeConfig{Provider: ForgeGitea, BaseURL: "https://other.example.test", Owner: "o", Repo: "r"}, false, false},
		{"provider never configured", named, gitea, true, true},
		{"provider removed since", named, gitea, false, false},
		{"provider configured since, elsewhere", gitea, ForgeConfig{Provider: ForgeGitea}, false, true},
	} {
		st := &State{Forge: tc.current, Forges: []ForgeConfig{tc.current}, ForgesConfigured: true}
		err := st.PublishForgeRead(tc.cfg, tc.unconfigured, nil, []MilestoneCount{{Title: "A"}}, nil)
		if (err == nil) != tc.ok || (st.ForgeMilestones[tc.cfg.Provider] != nil) != tc.ok {
			t.Errorf("%s: err %v, milestones %v; want recorded %v", tc.name, err, st.ForgeMilestones, tc.ok)
		}
	}
	// A read recorded with no configured target keeps its own, so a target configured later is still unsynced.
	st := &State{Forge: named, Forges: []ForgeConfig{named}, ForgesConfigured: true}
	if err := st.PublishForgeRead(gitea, true, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	other := gitea
	other.Repo = "other"
	if !st.SyncedAtFor(other).IsZero() || st.SyncedAtFor(gitea).IsZero() {
		t.Errorf("synced: other %v, read %v; want only the repository read", st.SyncedAtFor(other), st.SyncedAtFor(gitea))
	}
}
