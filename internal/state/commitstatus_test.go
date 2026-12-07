package state

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/c360studio/ateam/internal/review"
)

const (
	headFull = "abc1234def567890abc1234def567890abc12345"
	prURL    = "https://github.com/o/r/pull/7"
)

// statusesFor keeps only ctx's status from a chooser result.
func statusesFor(all []CommitStatus, ctx string) []CommitStatus {
	var out []CommitStatus
	for _, s := range all {
		if s.Context == ctx {
			out = append(out, s)
		}
	}
	return out
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestChooseStatusesD3Table(t *testing.T) {
	// Each row is one row of the D3 table in design.md; expected states and descriptions are copied from it.
	at := time.Date(2026, 11, 7, 10, 42, 59, 0, time.FixedZone("PST", -8*3600)) // 18:42 UTC
	approved := touchedChange{ID: "feat-1", Proposal: "openspec/changes/feat-1/proposal.md", ApprovedBy: "Ann Owner (2026-11-07)"}
	rec := func(sha, verdict string) *review.RecordComment {
		return &review.RecordComment{SHA: sha, Verdict: verdict, Agent: "codex", Model: "gpt-6-astra", Effort: "xhigh"}
	}
	for _, tc := range []struct {
		name string
		ctx  string
		in   statusInputs
		want []CommitStatus
	}{
		{name: "proposal: no touched change", ctx: StatusContextProposal, in: statusInputs{}},
		{name: "proposal: empty Approved-by", ctx: StatusContextProposal,
			in: statusInputs{Changes: []touchedChange{{ID: "feat-1", Proposal: "openspec/changes/feat-1/proposal.md"}}},
			want: []CommitStatus{{Context: "ateam/proposal", State: "pending", Description: "awaiting owner approval (OPEN-Q): feat-1",
				TargetURL: "https://github.com/o/r/blob/" + headFull + "/openspec/changes/feat-1/proposal.md"}}},
		{name: "proposal: approved but OPEN-Q hold open", ctx: StatusContextProposal,
			in: statusInputs{Changes: []touchedChange{{ID: "feat-1", Proposal: "openspec/changes/feat-1/proposal.md", ApprovedBy: "Ann", OpenQ: true}}},
			want: []CommitStatus{{Context: "ateam/proposal", State: "pending", Description: "awaiting owner approval (OPEN-Q): feat-1",
				TargetURL: "https://github.com/o/r/blob/" + headFull + "/openspec/changes/feat-1/proposal.md"}}},
		{name: "proposal: all approved", ctx: StatusContextProposal, in: statusInputs{Changes: []touchedChange{approved}},
			want: []CommitStatus{{Context: "ateam/proposal", State: "success", Description: "approved by Ann Owner (2026-11-07): feat-1",
				TargetURL: "https://github.com/o/r/blob/" + headFull + "/openspec/changes/feat-1/proposal.md"}}},
		{name: "proposal: approver shown without the digest token", ctx: StatusContextProposal,
			in: statusInputs{Changes: []touchedChange{{ID: "feat-1", Proposal: "openspec/changes/feat-1/proposal.md", ApprovedBy: "Ann Owner (2026-11-07) sha256:3f9a1c2b4d5e"}}},
			want: []CommitStatus{{Context: "ateam/proposal", State: "success", Description: "approved by Ann Owner (2026-11-07): feat-1",
				TargetURL: "https://github.com/o/r/blob/" + headFull + "/openspec/changes/feat-1/proposal.md"}}},
		{name: "proposal: stale approval wins over approved", ctx: StatusContextProposal,
			in: statusInputs{Changes: []touchedChange{approved, {ID: "feat-2", Proposal: "openspec/changes/feat-2/proposal.md", ApprovedBy: "Ann sha256:3f9a1c2b4d5e", Stale: true}}},
			want: []CommitStatus{{Context: "ateam/proposal", State: "pending", Description: "approval stale: feat-2",
				TargetURL: "https://github.com/o/r/blob/" + headFull + "/openspec/changes/feat-2/proposal.md"}}},
		{name: "proposal: awaiting approval wins over stale", ctx: StatusContextProposal,
			in: statusInputs{Changes: []touchedChange{{ID: "feat-2", Proposal: "openspec/changes/feat-2/proposal.md", ApprovedBy: "Ann sha256:3f9a1c2b4d5e", Stale: true}, {ID: "feat-3", Proposal: "openspec/changes/feat-3/proposal.md"}}},
			want: []CommitStatus{{Context: "ateam/proposal", State: "pending", Description: "awaiting owner approval (OPEN-Q): feat-3",
				TargetURL: "https://github.com/o/r/blob/" + headFull + "/openspec/changes/feat-3/proposal.md"}}},
		{name: "proposal: Gitea link", ctx: StatusContextProposal,
			in: statusInputs{Provider: ForgeGitea, PRURL: "https://forge.example/o/r/pulls/7", Changes: []touchedChange{approved}},
			want: []CommitStatus{{Context: "ateam/proposal", State: "success", Description: "approved by Ann Owner (2026-11-07): feat-1",
				TargetURL: "https://forge.example/o/r/src/commit/" + headFull + "/openspec/changes/feat-1/proposal.md"}}},
		{name: "handoff: no slot", ctx: StatusContextHandoff, in: statusInputs{}},
		{name: "handoff: checkpoint is not the head", ctx: StatusContextHandoff,
			in:   statusInputs{Handoff: &Handoff{CheckpointSHA: "0123456", UpdatedAt: at}},
			want: []CommitStatus{{Context: "ateam/handoff", State: "pending", Description: "handoff stale: at 0123456, head abc1234", TargetURL: prURL}}},
		{name: "handoff: stale wins over dirty", ctx: StatusContextHandoff,
			in:   statusInputs{Handoff: &Handoff{CheckpointSHA: "0123456", Dirty: true, UpdatedAt: at}},
			want: []CommitStatus{{Context: "ateam/handoff", State: "pending", Description: "handoff stale: at 0123456, head abc1234", TargetURL: prURL}}},
		{name: "handoff: dirty", ctx: StatusContextHandoff,
			in:   statusInputs{Handoff: &Handoff{CheckpointSHA: "abc1234d", Dirty: true, UpdatedAt: at}, HandoffURL: prURL + "#issuecomment-9"},
			want: []CommitStatus{{Context: "ateam/handoff", State: "pending", Description: "handoff at abc1234 has uncommitted changes", TargetURL: prURL + "#issuecomment-9"}}},
		{name: "handoff: fresh", ctx: StatusContextHandoff,
			in:   statusInputs{Handoff: &Handoff{CheckpointSHA: "abc1234", UpdatedAt: at}, HandoffURL: prURL + "#issuecomment-9"},
			want: []CommitStatus{{Context: "ateam/handoff", State: "success", Description: "handoff at abc1234, 2026-11-07T18:42Z", TargetURL: prURL + "#issuecomment-9"}}},
		{name: "record: none", ctx: StatusContextRecord, in: statusInputs{}},
		{name: "record: behind head", ctx: StatusContextRecord, in: statusInputs{Record: rec("0123456", "APPROVE")},
			want: []CommitStatus{{Context: "ateam/review-record", State: "pending", Description: "record at 0123456 is behind head abc1234", TargetURL: prURL}}},
		{name: "record: behind head wins over REQUEST CHANGES", ctx: StatusContextRecord, in: statusInputs{Record: rec("0123456", "REQUEST CHANGES")},
			want: []CommitStatus{{Context: "ateam/review-record", State: "pending", Description: "record at 0123456 is behind head abc1234", TargetURL: prURL}}},
		{name: "record: APPROVE", ctx: StatusContextRecord, in: statusInputs{Record: rec("abc1234", "APPROVE"), RecordURL: prURL + "#issuecomment-5"},
			want: []CommitStatus{{Context: "ateam/review-record", State: "success", Description: "APPROVE self-reported by codex (gpt-6-astra, xhigh) at abc1234", TargetURL: prURL + "#issuecomment-5"}}},
		{name: "record: REQUEST CHANGES", ctx: StatusContextRecord, in: statusInputs{Record: rec(headFull, "REQUEST CHANGES")},
			want: []CommitStatus{{Context: "ateam/review-record", State: "failure", Description: "REQUEST CHANGES self-reported by codex (gpt-6-astra, xhigh) at abc1234", TargetURL: prURL}}},
		{name: "record: other verdict", ctx: StatusContextRecord, in: statusInputs{Record: rec("abc1234", "other")},
			want: []CommitStatus{{Context: "ateam/review-record", State: "pending", Description: "record at abc1234 has no single verdict", TargetURL: prURL}}},
		{name: "record: no verdict", ctx: StatusContextRecord, in: statusInputs{Record: rec("abc1234", "")},
			want: []CommitStatus{{Context: "ateam/review-record", State: "pending", Description: "record at abc1234 has no single verdict", TargetURL: prURL}}},
		{name: "record: behind head, later commits pass the gate", ctx: StatusContextRecord, in: statusInputs{Record: rec("0123456", "APPROVE"), RecordCurrent: true},
			want: []CommitStatus{{Context: "ateam/review-record", State: "success", Description: "APPROVE self-reported by codex (gpt-6-astra, xhigh) at 0123456, current at head abc1234", TargetURL: prURL}}},
		{name: "record: REQUEST CHANGES carries over", ctx: StatusContextRecord, in: statusInputs{Record: rec("0123456", "REQUEST CHANGES"), RecordCurrent: true},
			want: []CommitStatus{{Context: "ateam/review-record", State: "failure", Description: "REQUEST CHANGES self-reported by codex (gpt-6-astra, xhigh) at 0123456, current at head abc1234", TargetURL: prURL}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.HeadSHA = headFull
			if tc.in.PRURL == "" {
				tc.in.PRURL = prURL
			}
			if got := statusesFor(chooseStatuses(tc.in), tc.ctx); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%s = %+v, want %+v", tc.ctx, got, tc.want)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestCleanDescription(t *testing.T) {
	long := strings.Repeat("a", 139) + "é" // 141 bytes: the é straddles byte 140
	for _, tc := range []struct{ name, in, want string }{
		{name: "short text unchanged", in: "handoff at abc1234", want: "handoff at abc1234"},
		{name: "control characters dropped", in: "APPROVE by co\x1b[31mdex\n\r\u2028x", want: "APPROVE by co[31mdexx"},
		{name: "exactly 140 bytes kept", in: strings.Repeat("b", 140), want: strings.Repeat("b", 140)},
		{name: "cut before a straddling rune", in: long, want: strings.Repeat("a", 139)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cleanDescription(tc.in); got != tc.want {
				t.Fatalf("cleanDescription(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeRepoFile(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	approvedProposal = "# Change\n\nApproved-by: Ann Owner (2026-11-07)\n"
	emptyProposal    = "# Change\n\nApproved-by:\n"
	doneTasks        = "## 1. Approval\n\n- [x] 1.1 Owner approves (#1).\n"
	openQTasks       = "## 1. Approval\n\n- [ ] 1.1 Owner approves (#1). Hold: OPEN-Q proposal awaits owner approval\n"
)

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
// spec: model-review / Review record run and the Claude review-pr adapter
func TestRecordStillCurrent(t *testing.T) {
	// The expected answers are the GitHub merge gate's later-commit rule (protocol § 4): a docs-only non-merge commit
	// or a merge of main touching none of the PR's files keeps a record; anything else needs a new review.
	const libGo = "package lib\n\n// a\n\n// b\n\n// c\n"
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	writeRepoFile(t, repo, "README.md", "# r\n")
	writeRepoFile(t, repo, "lib.go", libGo)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "init")
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	commit := func(msg string, files map[string]string) string {
		for rel, body := range files {
			writeRepoFile(t, repo, rel, body)
		}
		gitIn(t, repo, "add", "-A")
		gitIn(t, repo, "commit", "-q", "-m", msg)
		return gitIn(t, repo, "rev-parse", "HEAD")
	}
	// mainAdvances moves main (and origin/main) by one commit and returns to branch.
	mainAdvances := func(branch, rel, body string) {
		gitIn(t, repo, "checkout", "-q", "main")
		commit("main moves", map[string]string{rel: body})
		gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "main")
		gitIn(t, repo, "checkout", "-q", branch)
	}
	// pr starts a branch from main with one reviewed code commit and returns its sha.
	pr := func(name string) string {
		gitIn(t, repo, "checkout", "-q", "-b", name, "main")
		return commit("feat "+name, map[string]string{"feat_" + name + ".go": "package lib\n"})
	}

	pr("docs")
	docsRec := commit("change", map[string]string{"openspec/changes/x/proposal.md": "# p\n"})
	gitIn(t, repo, "mv", "openspec/changes/x", "openspec/changes/archive")
	commit("archive", map[string]string{"openspec/changes/archive/x/notes.yaml": "a: 1\n"})
	// Non-ASCII and newline names, which git C-quotes without -z, are still documents (#414 review).
	docsHead := commit("docs", map[string]string{"docs/guide.md": "# g\n", "docs/guide-é.md": "# é\n", "docs/line\nbreak.md": "# n\n"})

	codeRec := pr("code")
	codeHead := commit("code after record", map[string]string{"lib.go": "package lib // changed\n"})

	agentsRec := pr("agents")
	agentsHead := commit("reviewer contract", map[string]string{".agents/contracts/reviewer.md": "# c\n"})

	instrRec := pr("instructions")
	instrHead := commit("agent instructions", map[string]string{"AGENTS.md": "# a\n", ".agents/skills/handoff/SKILL.md": "# h\n"})

	adapterRec := pr("adapter")
	adapterHead := commit("claude review-pr adapter", map[string]string{".claude/skills/review-pr/SKILL.md": "# r\n"})

	cleanRec := pr("clean")
	mainAdvances("clean", "other.go", "package lib\n")
	gitIn(t, repo, "merge", "-q", "--no-ff", "-m", "Merge branch 'main' into clean", "main")
	cleanHead := gitIn(t, repo, "rev-parse", "HEAD")

	pr("dirty")
	dirtyRec := commit("pr edits lib.go", map[string]string{"lib.go": strings.Replace(libGo, "// a", "// a pr", 1)})
	mainAdvances("dirty", "lib.go", strings.Replace(libGo, "// c", "// c main", 1))
	gitIn(t, repo, "merge", "-q", "--no-ff", "-m", "Merge branch 'main' into dirty", "main")
	dirtyHead := gitIn(t, repo, "rev-parse", "HEAD")

	// #554: the merge brings main's spec edit, then the archive edits the same spec, so it is a PR file at the head.
	archiveRec := pr("archive")
	mainAdvances("archive", "openspec/specs/h/spec.md", "# h\n\nmain\n")
	gitIn(t, repo, "merge", "-q", "--no-ff", "-m", "Merge branch 'main' into archive", "main")
	archiveHead := commit("archive change", map[string]string{"openspec/specs/h/spec.md": "# h\n\nmain\n\narchived\n"})

	otherRec := pr("other")
	gitIn(t, repo, "checkout", "-q", "-b", "side", "main")
	commit("side", map[string]string{"side.md": "# s\n"})
	gitIn(t, repo, "checkout", "-q", "other")
	gitIn(t, repo, "merge", "-q", "--no-ff", "-m", "Merge branch 'side' into other", "side")
	otherHead := gitIn(t, repo, "rev-parse", "HEAD")

	ctx := context.Background()
	for _, tc := range []struct {
		name         string
		record, head string
		baseRef      string
		provider     ForgeProvider
		want         bool
	}{
		{"docs-only commits: a rename into archive, non-ASCII and newline names", docsRec, docsHead, "origin/main", ForgeGitHub, true},
		{"short record sha", docsRec[:7], docsHead, "origin/main", ForgeGitHub, true},
		{"code commit after the record", codeRec, codeHead, "origin/main", ForgeGitHub, false},
		{"markdown under the reviewer's contracts is code", agentsRec, agentsHead, "origin/main", ForgeGitHub, false},
		{"the Claude review-pr adapter is code (#467)", adapterRec, adapterHead, "origin/main", ForgeGitHub, false},
		{"agent instruction files are code (#606)", instrRec, instrHead, "origin/main", ForgeGitHub, false},
		{"clean merge of main", cleanRec, cleanHead, "origin/main", ForgeGitHub, true},
		{"merge of main touching a PR file", dirtyRec, dirtyHead, "origin/main", ForgeGitHub, false},
		{"merge of main touching a spec file the archive then changes (#554)", archiveRec, archiveHead, "origin/main", ForgeGitHub, true},
		{"merge of a branch that is not main", otherRec, otherHead, "origin/main", ForgeGitHub, false},
		{"record missing from the checkout", "0123456789abcdef0123456789abcdef01234567", docsHead, "origin/main", ForgeGitHub, false},
		{"record not an ancestor of head", codeHead, docsHead, "origin/main", ForgeGitHub, false},
		{"no base ref", docsRec, docsHead, "", ForgeGitHub, false},
		{"Gitea wants a new review after any commit", docsRec, docsHead, "origin/main", ForgeGitea, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := recordStillCurrent(ctx, tc.provider, repo, tc.baseRef, tc.record, tc.head); got != tc.want {
				t.Fatalf("recordStillCurrent = %v, want %v", got, tc.want)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
// spec: harness / Approval digest covers the change's spec deltas
func TestTouchedChangesAtHead(t *testing.T) {
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	// A change already on main is not one the PR touches.
	writeRepoFile(t, repo, "openspec/changes/on-main/proposal.md", emptyProposal)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "init")
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "main")

	branch := func(name string, files map[string]string) string {
		gitIn(t, repo, "checkout", "-q", "-b", name, "main")
		for rel, body := range files {
			writeRepoFile(t, repo, rel, body)
		}
		gitIn(t, repo, "add", "-A")
		gitIn(t, repo, "commit", "-q", "-m", name)
		sha := gitIn(t, repo, "rev-parse", "HEAD")
		gitIn(t, repo, "checkout", "-q", "main")
		return sha
	}
	approvedHead := branch("approved", map[string]string{
		"openspec/changes/feat-a/proposal.md": approvedProposal, "openspec/changes/feat-a/tasks.md": doneTasks, "main.go": "package main\n"})
	openQHead := branch("openq", map[string]string{
		"openspec/changes/feat-b/proposal.md": approvedProposal, "openspec/changes/feat-b/tasks.md": openQTasks})
	archivedHead := branch("archived", map[string]string{
		"openspec/changes/archive/2026-11-01-feat-c/proposal.md": approvedProposal, "openspec/changes/archive/2026-11-01-feat-c/tasks.md": doneTasks})
	twoHead := branch("two", map[string]string{
		"openspec/changes/feat-a/proposal.md": approvedProposal, "openspec/changes/feat-a/tasks.md": doneTasks,
		"openspec/changes/feat-d/proposal.md": emptyProposal, "openspec/changes/feat-d/tasks.md": doneTasks})
	// Bound approvals carry the digest of the files they approve; feat-g and feat-h change design.md after it.
	const design = "# Design\n\nD1 A.\n"
	bound := func(design []byte) string {
		return strings.Replace(emptyProposal, "Approved-by:", "Approved-by: Ann Owner (2026-11-07) sha256:"+ApprovalDigest([]byte(emptyProposal), design, nil), 1)
	}
	boundHead := branch("bound", map[string]string{
		"openspec/changes/feat-e/proposal.md": bound([]byte(design)), "openspec/changes/feat-e/design.md": design, "openspec/changes/feat-e/tasks.md": doneTasks})
	noDesignHead := branch("nodesign", map[string]string{
		"openspec/changes/feat-f/proposal.md": bound(nil), "openspec/changes/feat-f/tasks.md": doneTasks})
	staleHead := branch("stale", map[string]string{
		"openspec/changes/feat-g/proposal.md": bound([]byte(design)), "openspec/changes/feat-g/design.md": design + "D2 B.\n", "openspec/changes/feat-g/tasks.md": doneTasks})
	addedDesignHead := branch("addeddesign", map[string]string{
		"openspec/changes/feat-h/proposal.md": bound(nil), "openspec/changes/feat-h/design.md": design, "openspec/changes/feat-h/tasks.md": doneTasks})
	// feat-i carries an approved spec delta, feat-j edits its delta after approval, feat-k holds only files outside
	// OpenSpec's delta layout, which the digest leaves out (#602).
	const delta = "## ADDED Requirements\n"
	boundSpecs := func(specs map[string][]byte) string {
		return strings.Replace(emptyProposal, "Approved-by:", "Approved-by: Ann Owner (2026-11-07) sha256:"+ApprovalDigest([]byte(emptyProposal), nil, specs), 1)
	}
	withDelta := map[string][]byte{"specs/harness/spec.md": []byte(delta)}
	specHead := branch("spec", map[string]string{
		"openspec/changes/feat-i/proposal.md": boundSpecs(withDelta), "openspec/changes/feat-i/specs/harness/spec.md": delta, "openspec/changes/feat-i/tasks.md": doneTasks})
	staleSpecHead := branch("stalespec", map[string]string{
		"openspec/changes/feat-j/proposal.md": boundSpecs(withDelta), "openspec/changes/feat-j/specs/harness/spec.md": delta + "more\n", "openspec/changes/feat-j/tasks.md": doneTasks})
	notesHead := branch("notes", map[string]string{
		"openspec/changes/feat-k/proposal.md": boundSpecs(nil), "openspec/changes/feat-k/specs/notes.md": delta, "openspec/changes/feat-k/specs/a/b/spec.md": delta, "openspec/changes/feat-k/tasks.md": doneTasks})
	noneHead := branch("none", map[string]string{"main.go": "package main\n", "openspec/specs/harness/spec.md": "# spec\n"})

	pending := func(desc, file, sha string) []CommitStatus {
		return []CommitStatus{{Context: "ateam/proposal", State: "pending", Description: desc, TargetURL: "https://github.com/o/r/blob/" + sha + "/" + file}}
	}
	success := func(desc, file, sha string) []CommitStatus {
		return []CommitStatus{{Context: "ateam/proposal", State: "success", Description: desc, TargetURL: "https://github.com/o/r/blob/" + sha + "/" + file}}
	}
	for _, tc := range []struct {
		name, head string
		want       []CommitStatus
	}{
		{name: "approved change", head: approvedHead,
			want: success("approved by Ann Owner (2026-11-07): feat-a", "openspec/changes/feat-a/proposal.md", approvedHead)},
		{name: "OPEN-Q change", head: openQHead,
			want: pending("awaiting owner approval (OPEN-Q): feat-b", "openspec/changes/feat-b/proposal.md", openQHead)},
		{name: "archived change", head: archivedHead,
			want: success("approved by Ann Owner (2026-11-07): 2026-11-01-feat-c", "openspec/changes/archive/2026-11-01-feat-c/proposal.md", archivedHead)},
		{name: "two changes, one unapproved", head: twoHead,
			want: pending("awaiting owner approval (OPEN-Q): feat-d", "openspec/changes/feat-d/proposal.md", twoHead)},
		{name: "bound approval with design.md", head: boundHead,
			want: success("approved by Ann Owner (2026-11-07): feat-e", "openspec/changes/feat-e/proposal.md", boundHead)},
		{name: "bound approval, design.md absent at the head", head: noDesignHead,
			want: success("approved by Ann Owner (2026-11-07): feat-f", "openspec/changes/feat-f/proposal.md", noDesignHead)},
		{name: "design.md edited after approval", head: staleHead,
			want: pending("approval stale: feat-g", "openspec/changes/feat-g/proposal.md", staleHead)},
		{name: "design.md added after approval", head: addedDesignHead,
			want: pending("approval stale: feat-h", "openspec/changes/feat-h/proposal.md", addedDesignHead)},
		{name: "bound approval with a spec delta", head: specHead,
			want: success("approved by Ann Owner (2026-11-07): feat-i", "openspec/changes/feat-i/proposal.md", specHead)},
		{name: "spec delta edited after approval", head: staleSpecHead,
			want: pending("approval stale: feat-j", "openspec/changes/feat-j/proposal.md", staleSpecHead)},
		{name: "files outside the delta layout", head: notesHead,
			want: success("approved by Ann Owner (2026-11-07): feat-k", "openspec/changes/feat-k/proposal.md", notesHead)},
		{name: "no change touched", head: noneHead},
		{name: "head object missing locally", head: "0123456789abcdef0123456789abcdef01234567"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changes := touchedChanges(context.Background(), repo, "origin/main", tc.head)
			got := statusesFor(chooseStatuses(statusInputs{Provider: ForgeGitHub, HeadSHA: tc.head, PRURL: prURL, Changes: changes}), StatusContextProposal)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("proposal status = %+v (changes %+v), want %+v", got, changes, tc.want)
			}
		})
	}
}

// spec: harness / Judge approvals under the hold-my-beer opt-in
func TestJudgedProposalStatus(t *testing.T) {
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	writeRepoFile(t, repo, "README.md", "r\n")
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "init")
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	const (
		proposal = "# Change\n\nApproved-by:\nJudged-by:\n"
		policy   = `{"version":1,"model_tiers":{"frontier":["claude:opus"]},"effort_bands":{"claude":{"high":["high"]},"codex":{"high":["high"]},"gemini":{"high":["high"]}},"cross_provider":true,"hold_my_beer":true}`
	)
	judged := strings.Replace(proposal, "Judged-by:", "Judged-by: codex (gpt-6-astra, high) sha256:"+ApprovalDigest([]byte(proposal), nil, nil), 1)
	staleJudged := strings.Replace(proposal, "Judged-by:", "Judged-by: codex (gpt-6-astra, high) sha256:000000000000", 1)
	branch := func(name string, files map[string]string) string {
		gitIn(t, repo, "checkout", "-q", "-b", name, "main")
		for rel, body := range files {
			writeRepoFile(t, repo, rel, body)
		}
		gitIn(t, repo, "add", "-A")
		gitIn(t, repo, "commit", "-q", "-m", name)
		sha := gitIn(t, repo, "rev-parse", "HEAD")
		gitIn(t, repo, "checkout", "-q", "main")
		return sha
	}
	onHead := branch("on", map[string]string{".agents/review-policy.json": policy,
		"openspec/changes/feat-j/proposal.md": judged, "openspec/changes/feat-j/tasks.md": doneTasks})
	offHead := branch("off", map[string]string{
		"openspec/changes/feat-j/proposal.md": judged, "openspec/changes/feat-j/tasks.md": doneTasks})
	staleHead := branch("stale", map[string]string{".agents/review-policy.json": policy,
		"openspec/changes/feat-j/proposal.md": staleJudged, "openspec/changes/feat-j/tasks.md": doneTasks})
	// A current digest naming no approver waits like an empty line, on either line (#623 D3).
	digest := ApprovalDigest([]byte(proposal), nil, nil)
	unnamedHead := branch("unnamed", map[string]string{
		"openspec/changes/feat-j/proposal.md": strings.Replace(proposal, "Approved-by:", "Approved-by: sha256:"+digest, 1), "openspec/changes/feat-j/tasks.md": doneTasks})
	unnamedJudgedHead := branch("unnamed-judged", map[string]string{".agents/review-policy.json": policy,
		"openspec/changes/feat-j/proposal.md": strings.Replace(proposal, "Judged-by:", "Judged-by: sha256:"+digest, 1), "openspec/changes/feat-j/tasks.md": doneTasks})
	for _, tc := range []struct{ name, head, state, desc string }{
		{"opt-in on", onHead, "success", "judged by codex (gpt-6-astra, high): feat-j"},
		{"opt-in off", offHead, "pending", "awaiting owner approval (OPEN-Q): feat-j"},
		{"stale judged", staleHead, "pending", "approval stale: feat-j"},
		{"unnamed approval", unnamedHead, "pending", "awaiting owner approval (OPEN-Q): feat-j"},
		{"unnamed judged approval", unnamedJudgedHead, "pending", "awaiting owner approval (OPEN-Q): feat-j"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changes := touchedChanges(context.Background(), repo, "origin/main", tc.head)
			got := statusesFor(chooseStatuses(statusInputs{Provider: ForgeGitHub, HeadSHA: tc.head, PRURL: prURL, Changes: changes}), StatusContextProposal)
			want := []CommitStatus{{Context: "ateam/proposal", State: tc.state, Description: tc.desc,
				TargetURL: "https://github.com/o/r/blob/" + tc.head + "/openspec/changes/feat-j/proposal.md"}}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("proposal status = %+v (changes %+v), want %+v", got, changes, want)
			}
		})
	}
}

// fakeGHStatuses installs a gh that logs each call as GH_TOKEN|arg|arg..., answers the combined-status read from
// $FAKE_STATUS_JSON, and exits $FAKE_POST_EXIT (default 0) on a POST after printing a body that must never leak.
func fakeGHStatuses(t *testing.T, extra string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	t.Setenv("FORGE_CALL_LOG", log)
	t.Setenv("GH_TOKEN", "") // the logged token is the role token or nothing, never the developer's own
	writeFake(t, filepath.Join(dir, "gh"), "{ printf '%s' \"$GH_TOKEN\"; for a in \"$@\"; do printf '|%s' \"$a\"; done; printf '\\n'; } >> \"$FORGE_CALL_LOG\"\n"+
		extra+
		"case \"$*\" in\n"+
		"'api -X POST '*) echo 'response body secret-body' >&2; exit \"${FAKE_POST_EXIT:-0}\";;\n"+
		"'api repos/'*'/status?per_page=100') cat \"$FAKE_STATUS_JSON\";;\n"+
		"*) printf '[]';;\nesac\n")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func setStatusJSON(t *testing.T, body string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "status.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_STATUS_JSON", p)
}

func readCalls(t *testing.T, log string) [][]string {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line != "" {
			calls = append(calls, strings.Split(line, "|"))
		}
	}
	return calls
}

var threeStatuses = []CommitStatus{
	{Context: "ateam/proposal", State: "success", Description: "approved by Ann: feat-a", TargetURL: "https://github.com/o/r/blob/x/p.md"},
	{Context: "ateam/handoff", State: "success", Description: "handoff at abc1234, 2026-11-07T18:42Z", TargetURL: prURL},
	{Context: "ateam/review-record", State: "failure", Description: "REQUEST CHANGES by codex at abc1234", TargetURL: prURL},
}

// The latest ateam/handoff matches; ateam/proposal differs only in its description; ateam/review-record is absent.
const latestStatuses = `{"state":"pending","statuses":[` +
	`{"context":"ateam/handoff","state":"success","description":"handoff at abc1234, 2026-11-07T18:42Z"},` +
	`{"context":"ateam/proposal","state":"success","description":"approved by Ann: feat-old"},` +
	`{"context":"ci/build","state":"success","description":"ok"}]}`

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestPublishCommitStatusesGitHub(t *testing.T) {
	t.Setenv("ATEAM_TOKEN_READ", "fake-read")
	t.Setenv("ATEAM_TOKEN_WRITE", "fake-write")
	log := fakeGHStatuses(t, "")
	setStatusJSON(t, latestStatuses)
	res, err := PublishCommitStatuses(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}, headFull, threeStatuses)
	if err != nil {
		t.Fatal(err)
	}
	if want := (StatusResult{Posted: 2, Unchanged: 1}); res != want {
		t.Fatalf("result = %+v, want %+v", res, want)
	}
	want := [][]string{
		{"fake-read", "api", "repos/o/r/commits/" + headFull + "/status?per_page=100"},
		{"fake-write", "api", "-X", "POST", "repos/o/r/statuses/" + headFull, "-f", "state=success", "-f", "context=ateam/proposal",
			"-f", "description=approved by Ann: feat-a", "-f", "target_url=https://github.com/o/r/blob/x/p.md"},
		{"fake-write", "api", "-X", "POST", "repos/o/r/statuses/" + headFull, "-f", "state=failure", "-f", "context=ateam/review-record",
			"-f", "description=REQUEST CHANGES by codex at abc1234", "-f", "target_url=" + prURL},
	}
	if got := readCalls(t, log); !reflect.DeepEqual(got, want) {
		t.Fatalf("gh calls =\n%q\nwant\n%q", got, want)
	}

	// A second run against statuses that now all match posts nothing.
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	setStatusJSON(t, `{"statuses":[`+
		`{"context":"ateam/review-record","state":"failure","description":"REQUEST CHANGES by codex at abc1234"},`+
		`{"context":"ateam/proposal","state":"success","description":"approved by Ann: feat-a"},`+
		`{"context":"ateam/handoff","state":"success","description":"handoff at abc1234, 2026-11-07T18:42Z"}]}`)
	res, err = PublishCommitStatuses(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}, headFull, threeStatuses)
	if err != nil || res != (StatusResult{Unchanged: 3}) {
		t.Fatalf("second run = %+v, %v; want unchanged 3", res, err)
	}
	if calls := readCalls(t, log); len(calls) != 1 {
		t.Fatalf("second run made %d gh calls, want only the read: %q", len(calls), calls)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestPublishCommitStatusesGitHubWriteError(t *testing.T) {
	t.Setenv("ATEAM_TOKEN_WRITE", "fake-write-secret")
	t.Setenv("FAKE_POST_EXIT", "4")
	fakeGHStatuses(t, "")
	setStatusJSON(t, `{"statuses":[]}`)
	res, err := PublishCommitStatuses(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}, headFull, threeStatuses[:2])
	if want := "ateam/proposal on abc1234: gh exit 4"; err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
	if res != (StatusResult{Errors: 2}) {
		t.Fatalf("result = %+v, want errors 2", res)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
// spec: openspec/specs/harness/spec.md#Requirement: Forge token roles
func TestPublishCommitStatusesGitea(t *testing.T) {
	t.Setenv("ATEAM_TOKEN_READ", "fake-read")
	t.Setenv("ATEAM_TOKEN_WRITE", "fake-write")
	var mu sync.Mutex
	type call struct {
		method, path, auth string
		body               map[string]string
	}
	var calls []call
	postCode := http.StatusCreated
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]string
		_ = json.Unmarshal(raw, &body)
		mu.Lock()
		calls = append(calls, call{r.Method, r.URL.Path, r.Header.Get("Authorization"), body})
		code := postCode
		mu.Unlock()
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/o/r/commits/"+headFull+"/status":
			// Gitea names each status's state "status".
			_, _ = w.Write([]byte(`{"state":"pending","statuses":[` +
				`{"context":"ateam/handoff","status":"success","description":"handoff at abc1234, 2026-11-07T18:42Z"},` +
				`{"context":"ateam/proposal","status":"pending","description":"approved by Ann: feat-a"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/repos/o/r/statuses/"+headFull:
			w.WriteHeader(code)
			_, _ = w.Write([]byte(`{"message":"secret-body"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	cfg := ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "o", Repo: "r"}
	res, err := PublishCommitStatuses(context.Background(), t.TempDir(), cfg, headFull, threeStatuses)
	if err != nil {
		t.Fatal(err)
	}
	if want := (StatusResult{Posted: 2, Unchanged: 1}); res != want {
		t.Fatalf("result = %+v, want %+v", res, want)
	}
	want := []call{
		{method: "GET", path: "/api/v1/repos/o/r/commits/" + headFull + "/status", auth: "token fake-read"},
		{method: "POST", path: "/api/v1/repos/o/r/statuses/" + headFull, auth: "token fake-write",
			body: map[string]string{"context": "ateam/proposal", "state": "success", "description": "approved by Ann: feat-a", "target_url": "https://github.com/o/r/blob/x/p.md"}},
		{method: "POST", path: "/api/v1/repos/o/r/statuses/" + headFull, auth: "token fake-write",
			body: map[string]string{"context": "ateam/review-record", "state": "failure", "description": "REQUEST CHANGES by codex at abc1234", "target_url": prURL}},
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls =\n%+v\nwant\n%+v", calls, want)
	}

	mu.Lock()
	postCode = http.StatusForbidden
	mu.Unlock()
	_, err = PublishCommitStatuses(context.Background(), t.TempDir(), cfg, headFull, threeStatuses)
	if want := "ateam/proposal on abc1234: HTTP 403"; err == nil || err.Error() != want {
		t.Fatalf("write error = %v, want %q (no body, no token)", err, want)
	}
}

// statusRepo is a repository on main with origin/main, and a linked worktree on claude/pr-7 one commit ahead; it
// returns the root, the worktree, and the worktree's full head.
func statusRepo(t *testing.T) (root, wt, head string) {
	t.Helper()
	root, wt = t.TempDir(), filepath.Join(t.TempDir(), "pr-7")
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "commit", "-q", "--allow-empty", "-m", "init")
	gitIn(t, root, "update-ref", "refs/remotes/origin/main", "main")
	gitIn(t, root, "worktree", "add", "-q", "-b", "claude/pr-7", wt)
	gitIn(t, wt, "commit", "-q", "--allow-empty", "-m", "work")
	return root, wt, gitIn(t, wt, "rev-parse", "HEAD")
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestSyncCommitStatusesWorktreePRsOnly(t *testing.T) {
	t.Setenv("ATEAM_TOKEN_READ", "")
	t.Setenv("ATEAM_TOKEN_WRITE", "")
	root, wt, head := statusRepo(t)
	at := time.Date(2026, 11, 7, 18, 42, 0, 0, time.UTC)
	if err := Save(wt, &State{Handoffs: map[string]*Handoff{
		"claude@claude/pr-7": {Branch: "claude/pr-7", CheckpointSHA: head[:7], UpdatedAt: at},
		"codex@claude/pr-7":  {Branch: "claude/pr-7", CheckpointSHA: "0123456", UpdatedAt: at.Add(-time.Hour)},
	}}); err != nil {
		t.Fatal(err)
	}
	log := fakeGHStatuses(t, "")
	setStatusJSON(t, `{"statuses":[]}`)
	cards := []BoardCard{
		{ID: "GH-PR-7", Number: 7, Type: "pr", Column: "in-progress", Branch: "claude/pr-7", HeadSHA: head, URL: prURL, HandoffURL: prURL + "#issuecomment-9"},
		{ID: "GH-PR-8", Number: 8, Type: "pr", Column: "in-progress", Branch: "claude/pr-8", HeadSHA: head, URL: prURL},
		{ID: "GH-PR-6", Number: 6, Type: "pr", Column: "done", Merged: true, Branch: "claude/pr-7", HeadSHA: head, URL: prURL},
		{ID: "GH-5", Number: 5, Type: "issue", Column: "backlog", Branch: "claude/pr-7"},
	}
	res, err := SyncCommitStatuses(context.Background(), root, ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}, "origin/main", cards)
	if err != nil || res != (StatusResult{Posted: 1}) {
		t.Fatalf("sync statuses = %+v, %v; want posted 1 (the newest handoff, no change, no record)", res, err)
	}
	want := [][]string{
		{"", "api", "repos/o/r/commits/" + head + "/status?per_page=100"},
		{"", "api", "-X", "POST", "repos/o/r/statuses/" + head, "-f", "state=success", "-f", "context=ateam/handoff",
			"-f", "description=handoff at " + head[:7] + ", 2026-11-07T18:42Z", "-f", "target_url=" + prURL + "#issuecomment-9"},
	}
	if got := readCalls(t, log); !reflect.DeepEqual(got, want) {
		t.Fatalf("gh calls =\n%q\nwant\n%q", got, want)
	}
	if st, err := Load(root); err != nil || st.StatusWriteError != "" {
		t.Fatalf("status_write_error = %q (%v) after a clean sync, want empty", st.StatusWriteError, err)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestStatusWriteErrorRecordedAndCleared(t *testing.T) {
	root, wt, head := statusRepo(t)
	if err := Save(wt, &State{Handoffs: map[string]*Handoff{"claude@claude/pr-7": {Branch: "claude/pr-7", CheckpointSHA: head}}}); err != nil {
		t.Fatal(err)
	}
	fakeGHStatuses(t, "")
	setStatusJSON(t, `{"statuses":[]}`)
	t.Setenv("ATEAM_TOKEN_WRITE", "fake-write-secret")
	cards := []BoardCard{{ID: "GH-PR-7", Number: 7, Type: "pr", Column: "in-progress", Branch: "claude/pr-7", HeadSHA: head, URL: prURL}}
	cfg := ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}

	t.Setenv("FAKE_POST_EXIT", "1")
	if _, err := SyncCommitStatuses(context.Background(), root, cfg, "origin/main", cards); err == nil {
		t.Fatal("sync statuses reported no error for a rejected write")
	}
	raw, err := os.ReadFile(CacheFilePath(root))
	if err != nil {
		t.Fatal(err)
	}
	if want := `"status_write_error": "ateam/handoff on ` + head[:7] + `: gh exit 1"`; !strings.Contains(string(raw), want) {
		t.Fatalf("cache lacks %s:\n%s", want, raw)
	}
	if strings.Contains(string(raw), "secret") {
		t.Fatalf("cache holds a token or response body:\n%s", raw)
	}

	t.Setenv("FAKE_POST_EXIT", "0")
	if _, err := SyncCommitStatuses(context.Background(), root, cfg, "origin/main", cards); err != nil {
		t.Fatal(err)
	}
	if st, err := Load(root); err != nil || st.StatusWriteError != "" {
		t.Fatalf("status_write_error = %q (%v) after a clean publication, want cleared", st.StatusWriteError, err)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestBestEffortSyncWritesNoStatus(t *testing.T) {
	// Pickup, prune, board, MCP and the UI all sync through RefreshWithBestEffortSync; none may write a status.
	root, wt, head := statusRepo(t)
	gitIn(t, root, "remote", "add", "origin", "https://github.com/o/r.git")
	if err := Save(wt, &State{Handoffs: map[string]*Handoff{"claude@claude/pr-7": {Branch: "claude/pr-7", CheckpointSHA: head}}}); err != nil {
		t.Fatal(err)
	}
	log := fakeGHStatuses(t, "case \"$*\" in 'pr list --state open'*) printf '%s' '[{\"number\":7,\"title\":\"t\",\"state\":\"OPEN\",\"headRefName\":\"claude/pr-7\",\"headRefOid\":\""+head+"\"}]'; exit 0;; esac\n")
	setStatusJSON(t, `{"statuses":[]}`)
	st, err := RefreshWithBestEffortSync(context.Background(), root, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Activation: the sync ran and saw the worktree PR.
	if !st.hasCardsForProvider(ForgeGitHub) {
		t.Fatalf("best-effort sync made no GitHub cards (error %q); the test proves nothing", st.BoardSyncError)
	}
	for _, c := range readCalls(t, log) {
		// The open-milestones read (#416) is the one gh api call a sync makes; it reads no status.
		if len(c) > 1 && c[1] == "api" && !strings.Contains(strings.Join(c, " "), "/milestones?") {
			t.Fatalf("best-effort sync called gh api: %q", c)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestSyncKeepsCommentURLsOffCache(t *testing.T) {
	// A record and a handoff block reach the card with their links; the cached state.json never holds them.
	handoffBody := strings.TrimSpace(FormatFiveFieldPrompt(Handoff{Goal: "g", ChecksToRun: "task verify"}))
	for _, tc := range []struct {
		name  string
		cards func(t *testing.T, root string) []BoardCard
	}{
		{name: "github", cards: func(t *testing.T, root string) []BoardCard {
			comments, _ := json.Marshal(map[string]any{"comments": []map[string]string{
				{"body": handoffBody, "url": "https://github.com/o/r/pull/7#issuecomment-1"},
				{"body": reviewRecordBody, "url": "https://github.com/o/r/pull/7#issuecomment-2"},
				{"body": handoffBody, "url": "https://github.com/o/r/pull/7#issuecomment-3"},
				{"body": "thanks", "url": "https://github.com/o/r/pull/7#issuecomment-4"},
			}})
			installForgeCLI(t, "gh", "case \"$*\" in\n"+
				"'pr list --state open'*) printf '%s' '[{\"number\":7,\"title\":\"PR 7\",\"state\":\"OPEN\",\"headRefName\":\"claude/pr-7\"}]';;\n"+
				"'pr view 7 --json comments'*) printf '%s' '"+string(comments)+"';;\n"+
				"*) printf '[]';;\nesac\n")
			cards, err := SyncForgeBoard(context.Background(), root, ForgeConfig{Provider: ForgeGitHub})
			if err != nil {
				t.Fatal(err)
			}
			return cards
		}},
		{name: "gitea", cards: func(t *testing.T, root string) []BoardCard {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				switch {
				case strings.HasSuffix(r.URL.Path, "/issues/7/comments"):
					_ = json.NewEncoder(w).Encode([]map[string]string{
						{"body": handoffBody, "html_url": "https://github.com/o/r/pull/7#issuecomment-1"},
						{"body": reviewRecordBody, "html_url": "https://github.com/o/r/pull/7#issuecomment-2"},
						{"body": handoffBody, "html_url": "https://github.com/o/r/pull/7#issuecomment-3"},
					})
				case strings.HasSuffix(r.URL.Path, "/pulls") && q.Get("state") == "open" && q.Get("page") == "1":
					_ = json.NewEncoder(w).Encode([]map[string]any{{"number": 7, "title": "PR 7", "state": "open", "head": map[string]string{"ref": "claude/pr-7"}}})
				default:
					_, _ = w.Write([]byte(`[]`))
				}
			}))
			t.Cleanup(srv.Close)
			cards, err := SyncForgeBoard(context.Background(), root, ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "o", Repo: "r"})
			if err != nil {
				t.Fatal(err)
			}
			return cards
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := reviewRepo(t)
			cards := tc.cards(t, root)
			var card *BoardCard
			for i := range cards {
				if cards[i].Number == 7 && isPRCard(cards[i]) {
					card = &cards[i]
				}
			}
			if card == nil || card.Review == nil {
				t.Fatalf("PR #7 card or record missing: %+v", cards)
			}
			if card.ReviewURL != "https://github.com/o/r/pull/7#issuecomment-2" || card.HandoffURL != "https://github.com/o/r/pull/7#issuecomment-3" {
				t.Fatalf("record URL %q, handoff URL %q; want comments 2 and 3", card.ReviewURL, card.HandoffURL)
			}
			with := defaultState()
			with.MergeForgeCards(cards, ForgeGitHub)
			without := defaultState()
			stripped := append([]BoardCard(nil), cards...)
			for i := range stripped {
				stripped[i].ReviewURL, stripped[i].HandoffURL = "", ""
			}
			without.MergeForgeCards(stripped, ForgeGitHub)
			without.UpdatedAt, without.BoardSyncedAt, without.ForgeSyncedAt = with.UpdatedAt, with.BoardSyncedAt, with.ForgeSyncedAt
			a, _ := json.MarshalIndent(with, "", "  ")
			b, _ := json.MarshalIndent(without, "", "  ")
			if string(a) != string(b) || strings.Contains(string(a), "issuecomment") {
				t.Fatalf("cached state differs with comment URLs:\n%s\nwithout:\n%s", a, b)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestPostPRHandoffCommentReturnsPRHead(t *testing.T) {
	t.Run("github", func(t *testing.T) {
		widenHandoffReadBudget(t)
		installForgeCLI(t, "gh", "case \"$*\" in\n"+
			"'pr comment'*) printf '%s\\n' 'https://github.com/o/r/pull/7#issuecomment-42';;\n"+
			"'pr list --head claude/x --state open --json number,headRefOid,url --limit 1') printf '%s' '[{\"number\":7,\"headRefOid\":\""+headFull+"\",\"url\":\"https://github.com/o/r/pull/7\"}]';;\n"+
			"*) exit 1;;\nesac\n")
		post, err := PostPRHandoffComment(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitHub}, "claude/x", "Goal: g")
		want := HandoffPost{Posted: true, Number: 7, HeadSHA: headFull, PRURL: "https://github.com/o/r/pull/7", CommentURL: "https://github.com/o/r/pull/7#issuecomment-42"}
		if err != nil || post != want {
			t.Fatalf("post = %+v, %v; want %+v", post, err, want)
		}
	})
	t.Run("gitea", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/o/r/pulls" && r.URL.Query().Get("page") == "1":
				_, _ = w.Write([]byte(`[{"number":7,"title":"t","state":"open","html_url":"https://forge.example/o/r/pulls/7","head":{"ref":"claude/x","sha":"` + headFull + `"}}]`))
			case r.Method == http.MethodPost && r.URL.Path == "/api/v1/repos/o/r/issues/7/comments":
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":42,"html_url":"https://forge.example/o/r/pulls/7#issuecomment-42","body":"Goal: g"}`))
			default:
				_, _ = w.Write([]byte(`[]`))
			}
		}))
		defer srv.Close()
		post, err := PostPRHandoffComment(context.Background(), t.TempDir(), ForgeConfig{Provider: ForgeGitea, BaseURL: srv.URL, Owner: "o", Repo: "r"}, "claude/x", "Goal: g")
		want := HandoffPost{Posted: true, Number: 7, HeadSHA: headFull, PRURL: "https://forge.example/o/r/pulls/7", CommentURL: "https://forge.example/o/r/pulls/7#issuecomment-42"}
		if err != nil || post != want {
			t.Fatalf("post = %+v, %v; want %+v", post, err, want)
		}
	})
}

// spec: openspec/specs/harness/spec.md#Requirement: Informational commit statuses on the PR head
func TestRecordCommitStatus(t *testing.T) {
	// The fake gh is a freshly written script; lift the per-call bound so its first exec on a loaded machine cannot
	// turn a write into a timeout (#414 review).
	orig := statusCallTimeout
	statusCallTimeout = time.Minute
	t.Cleanup(func() { statusCallTimeout = orig })
	t.Setenv("ATEAM_TOKEN_WRITE", "fake-write")
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	gitIn(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	head := gitIn(t, repo, "rev-parse", "HEAD")
	cfg := ForgeConfig{Provider: ForgeGitHub, Owner: "o", Repo: "r"}
	rec := review.RecordComment{SHA: head[:7], Verdict: "REQUEST CHANGES", Agent: "codex", Model: "gpt-6-astra", Effort: "high"}

	log := fakeGHStatuses(t, "")
	setStatusJSON(t, `{"statuses":[]}`)
	res, err := RecordCommitStatus(context.Background(), repo, cfg, rec)
	if err != nil || res != (StatusResult{Posted: 1}) {
		t.Fatalf("RecordCommitStatus = %+v, %v; want posted 1", res, err)
	}
	// The short Reviewed at sha is written as the full one, and only the record context is written.
	want := []string{"fake-write", "api", "-X", "POST", "repos/o/r/statuses/" + head, "-f", "state=failure", "-f", "context=ateam/review-record",
		"-f", "description=REQUEST CHANGES self-reported by codex (gpt-6-astra, high) at " + head[:7]}
	if calls := readCalls(t, log); len(calls) != 2 || !reflect.DeepEqual(calls[1], want) {
		t.Fatalf("gh calls = %q, want the status read then %q", calls, want)
	}

	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	rec.SHA = "0123456789abcdef0123456789abcdef01234567"
	res, err = RecordCommitStatus(context.Background(), repo, cfg, rec)
	if want := "ateam/review-record: reviewed commit 0123456 is not in this checkout"; err == nil || err.Error() != want || res != (StatusResult{Errors: 1}) {
		t.Fatalf("missing commit = %+v, %v; want errors 1 and %q", res, err, want)
	}
	if calls := readCalls(t, log); len(calls) != 0 {
		t.Fatalf("a missing commit still called gh: %q", calls)
	}
}

// TestRepoHTMLURLUsesTheFinalEndpoint: the repository URL is the PR URL before its final /pull/<n> or /pulls/<n>,
// so an owner or subpath named like a route stays in it (#623 R1). Wants are written by hand.
//
// spec: harness / Informational commit statuses on the PR head
func TestRepoHTMLURLUsesTheFinalEndpoint(t *testing.T) {
	for in, want := range map[string]string{
		"https://github.com/o/r/pull/7":             "https://github.com/o/r",
		"http://gitea.local:3000/o/r/pulls/7":       "http://gitea.local:3000/o/r",
		"https://github.com/pulls/r/pull/7":         "https://github.com/pulls/r",
		"https://h.example/git/pull/r/pulls/7":      "https://h.example/git/pull/r",
		"https://h.example/issues/2026/o/r/pulls/7": "https://h.example/issues/2026/o/r",
		"https://github.com/o/r/issues/7":           "",
		"https://github.com/o/r/pull/7/files":       "",
	} {
		if got := repoHTMLURL(in); got != want {
			t.Errorf("repoHTMLURL(%q) = %q, want %q", in, got, want)
		}
	}
}
