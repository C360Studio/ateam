package state

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestApprovalDigest(t *testing.T) {
	const empty = "# C\n\nApproved-by:\n\nWhy\n"
	// Pinned from the shell, an oracle independent of this package:
	//   printf 'proposal.md 10\n# C\n\n\nWhy\n' | shasum -a 256 | cut -c1-12
	//   printf 'proposal.md 10\n# C\n\n\nWhy\ndesign.md 3\nD.\n' | shasum -a 256 | cut -c1-12
	if got := ApprovalDigest([]byte(empty), nil, nil); got != "dc711ee07ab1" {
		t.Fatalf("digest without design.md = %s, want dc711ee07ab1", got)
	}
	if got := ApprovalDigest([]byte(empty), []byte("D.\n"), nil); got != "62fb9eca2544" {
		t.Fatalf("digest with design.md = %s, want 62fb9eca2544", got)
	}
	base := ApprovalDigest([]byte(empty), []byte("D.\n"), nil)
	same := map[string][2]string{
		"line filled":            {"# C\n\nApproved-by: Ann (2026-11-09)\n\nWhy\n", "D.\n"},
		"line filled with token": {"# C\n\nApproved-by: Ann (2026-11-09) sha256:000000000000\n\nWhy\n", "D.\n"},
		"CRLF line endings":      {strings.ReplaceAll(empty, "\n", "\r\n"), "D.\r\n"},
	}
	for name, files := range same {
		if got := ApprovalDigest([]byte(files[0]), []byte(files[1]), nil); got != base {
			t.Errorf("%s: digest %s, want %s", name, got, base)
		}
	}
	differ := map[string][2]string{
		"proposal edited":        {"# C\n\nApproved-by:\n\nWhy.\n", "D.\n"},
		"design edited":          {empty, "D!\n"},
		"fenced example edited":  {"# C\n\n```\nApproved-by: x\n```\nApproved-by:\n\nWhy\n", "D.\n"},
		"design emptied":         {empty, ""},
		"bytes moved across two": {"# C\n\nApproved-by:\n\nWhy\nD", ".\n"},
	}
	for name, files := range differ {
		if got := ApprovalDigest([]byte(files[0]), []byte(files[1]), nil); got == base {
			t.Errorf("%s: digest unchanged at %s", name, got)
		}
	}
	if ApprovalDigest([]byte(empty), nil, nil) == ApprovalDigest([]byte(empty), []byte{}, nil) {
		t.Error("an empty design.md digests like an absent one; adding it must make an approval stale")
	}
	// The real header follows a fenced example; filling it must not change the digest.
	fenced := "```\nApproved-by: <name>\n```\nApproved-by:\n"
	if ApprovalDigest([]byte(fenced), nil, nil) != ApprovalDigest([]byte(strings.Replace(fenced, "Approved-by:\n", "Approved-by: Ann (2026-11-09)\n", 1)), nil, nil) {
		t.Error("filling the unfenced header after a fenced example changed the digest")
	}
}

// spec: harness / Approval digest covers the change's spec deltas
func TestApprovalDigestSpecDeltas(t *testing.T) {
	const empty = "# C\n\nApproved-by:\n\nWhy\n"
	// Pinned from the shell, independent of this package:
	//   printf 'proposal.md 10\n# C\n\n\nWhy\nspecs/a/spec.md 3\nA.\n' | shasum -a 256 | cut -c1-12
	//   printf 'proposal.md 10\n# C\n\n\nWhy\ndesign.md 3\nD.\nspecs/a/spec.md 3\nA.\nspecs/b/spec.md 3\nB.\n' | shasum -a 256 | cut -c1-12
	//   printf 'proposal.md 10\n# C\n\n\nWhy\nspecs/a/spec.md 0\n' | shasum -a 256 | cut -c1-12
	for name, tc := range map[string]struct {
		design []byte
		specs  map[string][]byte
		want   string
	}{
		"no deltas keeps the two-file digest": {nil, nil, "dc711ee07ab1"},
		"empty map keeps the two-file digest": {nil, map[string][]byte{}, "dc711ee07ab1"},
		"one delta":                           {nil, map[string][]byte{"specs/a/spec.md": []byte("A.\n")}, "909c94522d76"},
		"two deltas in path order":            {[]byte("D.\n"), map[string][]byte{"specs/b/spec.md": []byte("B.\n"), "specs/a/spec.md": []byte("A.\n")}, "d8bb6d8969b4"},
		"CRLF delta":                          {[]byte("D.\r\n"), map[string][]byte{"specs/b/spec.md": []byte("B.\r\n"), "specs/a/spec.md": []byte("A.\r\n")}, "d8bb6d8969b4"},
		"empty delta still counts":            {nil, map[string][]byte{"specs/a/spec.md": nil}, "5ff300482856"},
	} {
		if got := ApprovalDigest([]byte(empty), tc.design, tc.specs); got != tc.want {
			t.Errorf("%s: digest %s, want %s", name, got, tc.want)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestParseApproval(t *testing.T) {
	for _, tc := range []struct{ value, name, digest string }{
		{"", "", ""},
		{"Ann (2026-11-09)", "Ann (2026-11-09)", ""},
		{"Ann (2026-11-09) sha256:3f9a1c2b4d5e", "Ann (2026-11-09)", "3f9a1c2b4d5e"},
		{"  Ann Owner (2026-11-09)   sha256:3f9a1c2b4d5e  ", "Ann Owner (2026-11-09)", "3f9a1c2b4d5e"},
		{"sha256:3f9a1c2b4d5e", "", "3f9a1c2b4d5e"},
		{"Ann (2026-11-09) sha256:XYZ", "Ann (2026-11-09) sha256:XYZ", ""},
		{"Ann sha256:3f9a1c2b4d5e (2026-11-09)", "Ann sha256:3f9a1c2b4d5e (2026-11-09)", ""},
	} {
		if name, digest := parseApproval(tc.value); name != tc.name || digest != tc.digest {
			t.Errorf("parseApproval(%q) = %q, %q; want %q, %q", tc.value, name, digest, tc.name, tc.digest)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestCheckOpenSpecApprovalStates(t *testing.T) {
	t.Setenv("PATH", gitOnlyPath(t)) // git, but no host openspec validating these fixtures
	const (
		proposal = "# Change\n\nApproved-by:\n\n## Decisions you are making by approving\n\n- Nothing changes for any user of this fixture.\n\n## Why\n"
		design   = "# Design\n\nD1 A.\n"
		tasks    = "## 1. Tasks\n\n- [ ] 1.1 Do it\n"
	)
	digest := ApprovalDigest([]byte(proposal), []byte(design), nil)
	bound := strings.Replace(proposal, "Approved-by:", "Approved-by: Ann (2026-11-09) sha256:"+digest, 1)
	unbound := strings.Replace(proposal, "Approved-by:", "Approved-by: Ann (2026-11-09)", 1)

	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	writeRepoFile(t, repo, "openspec/config.yaml", "schema: spec-driven\n")
	for _, id := range []string{"ok", "edited", "dirty", "loose", "dropped", "unstaged"} {
		writeRepoFile(t, repo, "openspec/changes/"+id+"/tasks.md", tasks)
		writeRepoFile(t, repo, "openspec/changes/"+id+"/design.md", design)
		writeRepoFile(t, repo, "openspec/changes/"+id+"/proposal.md", bound)
	}
	writeRepoFile(t, repo, "openspec/changes/loose/proposal.md", unbound)
	writeRepoFile(t, repo, "openspec/changes/archive/2026-01-01-old/proposal.md", unbound)
	writeRepoFile(t, repo, "openspec/changes/archive/2026-01-01-old/tasks.md", tasks)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "approve")

	// Only the unbound in-flight change warns; the archived one is never checked.
	out, code, err := CheckOpenSpec(context.Background(), repo)
	if code != 0 || err != nil {
		t.Fatalf("all bound or unbound: code=%d err=%v out=%s", code, err, out)
	}
	wantWarn := "warning: openspec/changes/loose/proposal.md: approval unbound (Approved-by: has no sha256: digest); re-approve with sha256:" + digest + "\n"
	if !strings.Contains(out, wantWarn) || strings.Count(out, "warning:") != 1 {
		t.Fatalf("want exactly the loose warning %q, got:\n%s", wantWarn, out)
	}

	writeRepoFile(t, repo, "openspec/changes/edited/design.md", design+"D2 B.\n")
	gitIn(t, repo, "commit", "-q", "-am", "edit design")
	sha := gitIn(t, repo, "rev-parse", "--short=7", "HEAD")
	gitIn(t, repo, "rm", "-q", "openspec/changes/dropped/design.md")
	gitIn(t, repo, "commit", "-q", "-m", "drop design")
	dropSha := gitIn(t, repo, "rev-parse", "--short=7", "HEAD")
	writeRepoFile(t, repo, "openspec/changes/dirty/proposal.md", bound+"\nOne more line.\n")
	if err := os.Remove(filepath.Join(repo, "openspec/changes/unstaged/design.md")); err != nil {
		t.Fatal(err)
	}

	out, code, err = CheckOpenSpec(context.Background(), repo)
	if code != 1 || err == nil {
		t.Fatalf("stale approvals: code=%d err=%v, want exit 1; out=%s", code, err, out)
	}
	editedNow := ApprovalDigest([]byte(bound), []byte(design+"D2 B.\n"), nil)
	dirtyNow := ApprovalDigest([]byte(bound+"\nOne more line.\n"), []byte(design), nil)
	droppedNow := ApprovalDigest([]byte(bound), nil, nil)
	for _, want := range []string{
		"openspec/changes/edited/proposal.md: approval sha256:" + digest + " is stale; design.md changed since (last commit " + sha + "); re-approve with sha256:" + editedNow + "\n",
		"openspec/changes/dirty/proposal.md: approval sha256:" + digest + " is stale; proposal.md changed since (uncommitted); re-approve with sha256:" + dirtyNow + "\n",
		"openspec/changes/dropped/proposal.md: approval sha256:" + digest + " is stale; design.md changed since (last commit " + dropSha + "); re-approve with sha256:" + droppedNow + "\n",
		"openspec/changes/unstaged/proposal.md: approval sha256:" + digest + " is stale; design.md changed since (uncommitted); re-approve with sha256:" + droppedNow + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "openspec/changes/ok/") {
		t.Errorf("the approved change is reported:\n%s", out)
	}

	changes, err := ScanOpenSpecQueue(repo)
	if err != nil {
		t.Fatal(err)
	}
	queue, _ := FormatOpenSpecQueue(changes)
	for _, want := range []string{
		"approved sha256:" + digest,
		"stale approval (design.md edited at " + sha + ")",
		"stale approval (proposal.md uncommitted)",
		"approval unbound",
		"digest   sha256:" + editedNow + " is the current digest to approve with",
	} {
		if !strings.Contains(queue, want) {
			t.Errorf("queue missing %q:\n%s", want, queue)
		}
	}
}

// spec: harness / Approval digest covers the change's spec deltas
func TestCheckOpenSpecSpecDeltaApproval(t *testing.T) {
	t.Setenv("PATH", gitOnlyPath(t)) // git, but no host openspec validating these fixtures
	const (
		proposal = "# Change\n\nApproved-by:\n\n## Why\n"
		tasks    = "## 1. Approval\n\n- [ ] 1.1 Hold: OPEN-Q proposal awaits owner approval\n\n## 2. Tasks\n\n- [ ] 2.1 Do it\n"
		delta    = "## ADDED Requirements\n\n### Requirement: Thing\n\nThe thing SHALL work.\n\n#### Scenario: Works\n\n- **WHEN** used\n- **THEN** it works\n"
	)
	withDelta := map[string][]byte{"specs/harness/spec.md": []byte(delta)}
	bind := func(specs map[string][]byte) string {
		return strings.Replace(proposal, "Approved-by:", "Approved-by: Ann (2026-12-06) sha256:"+ApprovalDigest([]byte(proposal), nil, specs), 1)
	}
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	writeRepoFile(t, repo, "openspec/config.yaml", "schema: spec-driven\n")
	for _, id := range []string{"ok", "edited", "dirty", "deleted", "lifecycle"} {
		writeRepoFile(t, repo, "openspec/changes/"+id+"/tasks.md", tasks)
		writeRepoFile(t, repo, "openspec/changes/"+id+"/proposal.md", bind(withDelta))
		writeRepoFile(t, repo, "openspec/changes/"+id+"/specs/harness/spec.md", delta)
	}
	for _, id := range []string{"added", "notes"} {
		writeRepoFile(t, repo, "openspec/changes/"+id+"/tasks.md", tasks)
		writeRepoFile(t, repo, "openspec/changes/"+id+"/proposal.md", bind(nil))
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "approve")
	if out, code, err := CheckOpenSpec(context.Background(), repo); code != 0 || err != nil {
		t.Fatalf("all approved: code=%d err=%v out=%s", code, err, out)
	}

	writeRepoFile(t, repo, "openspec/changes/edited/specs/harness/spec.md", delta+"- **AND** more\n")
	gitIn(t, repo, "commit", "-q", "-am", "edit delta")
	editSha := gitIn(t, repo, "rev-parse", "--short=7", "HEAD")
	gitIn(t, repo, "rm", "-q", "openspec/changes/deleted/specs/harness/spec.md")
	gitIn(t, repo, "commit", "-q", "-m", "drop delta")
	dropSha := gitIn(t, repo, "rev-parse", "--short=7", "HEAD")
	writeRepoFile(t, repo, "openspec/changes/dirty/specs/harness/spec.md", delta+"\n")
	writeRepoFile(t, repo, "openspec/changes/added/specs/extra/spec.md", delta)
	// Not OpenSpec's delta layout, so outside the digest (#602 D1 A).
	writeRepoFile(t, repo, "openspec/changes/notes/specs/notes.md", "scratch\n")
	writeRepoFile(t, repo, "openspec/changes/notes/specs/a/b/spec.md", delta)
	// The approving edit and task ticks leave the digest alone (D2 A).
	writeRepoFile(t, repo, "openspec/changes/lifecycle/tasks.md", "## 1. Approval\n\n- [x] 1.1 Approved\n\n## 2. Tasks\n\n- [x] 2.1 Do it\n- [ ] 2.2 Review round\n")

	out, code, err := CheckOpenSpec(context.Background(), repo)
	if code != 1 || err == nil {
		t.Fatalf("stale deltas: code=%d err=%v, want exit 1; out=%s", code, err, out)
	}
	for _, want := range []string{
		"openspec/changes/edited/proposal.md: approval sha256:",
		"specs/harness/spec.md changed since (last commit " + editSha + ")",
		"openspec/changes/deleted/proposal.md: approval sha256:",
		"specs/harness/spec.md changed since (last commit " + dropSha + ")",
		"openspec/changes/dirty/proposal.md: approval sha256:",
		"specs/harness/spec.md changed since (uncommitted)",
		"openspec/changes/added/proposal.md: approval sha256:",
		"specs/extra/spec.md changed since (uncommitted)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	for _, id := range []string{"ok", "notes", "lifecycle"} {
		if strings.Contains(out, "openspec/changes/"+id+"/") {
			t.Errorf("%s is reported stale:\n%s", id, out)
		}
	}
	editedNow := ApprovalDigest([]byte(bind(withDelta)), nil, map[string][]byte{"specs/harness/spec.md": []byte(delta + "- **AND** more\n")})
	if want := "is stale; specs/harness/spec.md changed since (last commit " + editSha + "); re-approve with sha256:" + editedNow + "\n"; !strings.Contains(out, want) {
		t.Errorf("missing %q in:\n%s", want, out)
	}

	// readSpecDeltas reads back from disk exactly what was approved.
	specs, err := readSpecDeltas(filepath.Join(repo, "openspec/changes/ok"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ApprovalDigest([]byte(bind(withDelta)), nil, specs), ApprovalDigest([]byte(proposal), nil, withDelta); got != want {
		t.Errorf("digest read from disk = %s, want the approved %s", got, want)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestQueuePrintsDigestForUnapprovedChange(t *testing.T) {
	dir := t.TempDir()
	const proposal = "# Change\n\nApproved-by:\n"
	writeRepoFile(t, dir, "openspec/changes/c1/proposal.md", proposal)
	writeRepoFile(t, dir, "openspec/changes/c1/tasks.md", "## 1. Approval\n\n- [ ] 1.1 Hold: OPEN-Q proposal awaits owner approval.\n")
	changes, err := ScanOpenSpecQueue(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := changes[0].Approval.State; got != ApprovalUnapproved {
		t.Fatalf("state = %q, want unapproved", got)
	}
	out, _ := FormatOpenSpecQueue(changes)
	if want := "sha256:" + ApprovalDigest([]byte(proposal), nil, nil) + " is the current digest"; !strings.Contains(out, want) {
		t.Fatalf("queue missing %q:\n%s", want, out)
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestApproveEdits(t *testing.T) {
	date := time.Date(2026, 11, 9, 23, 0, 0, 0, time.UTC)
	const design = "# Design\n"
	for _, tc := range []struct {
		name, proposal, tasks, wantTasks string
	}{
		{name: "hold leads the task",
			proposal:  "# C\n\nApproved-by:\n",
			tasks:     "## 1. Approval\n\n- [ ] 1.1 Hold: OPEN-Q proposal awaits owner approval. Owner approves (#1).\n- [ ] 1.2 Next\n",
			wantTasks: "## 1. Approval\n\n- [ ] 1.1 Owner approves (#1).\n- [ ] 1.2 Next\n"},
		{name: "hold trails the task",
			proposal:  "# C\n\nApproved-by:\n",
			tasks:     "## 1. Approval\n\n- [ ] 1.1 Owner approves (#1). Hold: OPEN-Q proposal awaits owner approval\n",
			wantTasks: "## 1. Approval\n\n- [ ] 1.1 Owner approves (#1).\n"},
		{name: "hold on its own line, CRLF",
			proposal:  "```\r\nApproved-by: <name>\r\n```\r\nApproved-by:\r\n",
			tasks:     "## 1. Approval\r\n\r\n- [ ] 1.1 Owner approves\r\n  Hold: OPEN-Q proposal awaits owner approval\r\n- [x] 1.2 Done\r\n",
			wantTasks: "## 1. Approval\r\n\r\n- [ ] 1.1 Owner approves\r\n- [x] 1.2 Done\r\n"},
		{name: "an earlier owner decision hold stays",
			proposal:  "# C\n\nApproved-by:\n",
			tasks:     "## 1. Approval\n\n- [ ] 1.1 Decide rollout\n  Hold: OPEN-Q choose rollout region\n- [ ] 1.2 Owner approves\n  Hold: OPEN-Q proposal awaits owner approval\n",
			wantTasks: "## 1. Approval\n\n- [ ] 1.1 Decide rollout\n  Hold: OPEN-Q choose rollout region\n- [ ] 1.2 Owner approves\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := ApprovalDigest([]byte(tc.proposal), []byte(design), nil)
			p, tasks, err := ApproveEdits([]byte(tc.proposal), []byte(design), []byte(tc.tasks), nil, " Ann Owner ", date)
			if err != nil {
				t.Fatal(err)
			}
			if string(tasks) != tc.wantTasks {
				t.Fatalf("tasks = %q, want %q", tasks, tc.wantTasks)
			}
			value, _ := ParseProposal(p)
			name, digest := parseApproval(value)
			if name != "Ann Owner (2026-11-09)" || digest != before {
				t.Fatalf("read back %q, %q; want Ann Owner (2026-11-09), %s", name, digest, before)
			}
			if after := ApprovalDigest(p, []byte(design), nil); after != before {
				t.Fatalf("digest moved from %s to %s", before, after)
			}
			if a := approvalOf(p, []byte(design), nil, optInOff); a.State != ApprovalApproved {
				t.Fatalf("approval after ApproveEdits = %+v, want approved", a)
			}
			if _, _, err := ParseTasksMarkdown("tasks.md", tasks); err != nil {
				t.Fatal(err)
			}
		})
	}
	if _, _, err := ApproveEdits([]byte("Approved-by:\n"), nil, []byte("## 1. T\n\n- [ ] 1.1 Do it\n"), nil, "Ann", date); err == nil {
		t.Error("tasks.md without the OPEN-Q hold: want an error")
	}
	decision := []byte("## 1. T\n\n- [ ] 1.1 Decide rollout\n  Hold: OPEN-Q choose rollout region\n")
	if _, got, err := ApproveEdits([]byte("Approved-by:\n"), nil, decision, nil, "Ann", date); err == nil {
		t.Errorf("tasks.md with only an unrelated OPEN-Q hold: want an error, got tasks %q", got)
	}
	if _, _, err := ApproveEdits([]byte("# C\n```\nApproved-by:\n```\n"), nil, []byte("- [ ] 1.1 Hold: OPEN-Q proposal awaits owner approval\n"), nil, "Ann", date); err == nil {
		t.Error("proposal.md with only a fenced Approved-by: want an error")
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func FuzzApproveEditsKeepsDigest(f *testing.F) {
	f.Add("# C\n\n", "\n## Why\n", "Ann")
	f.Add("```\nApproved-by: x\n```\n", "", "Bob")
	f.Add("~~~\n", "\n~~~\n", "Cy") // header fenced: ApproveEdits must refuse
	f.Add("a\r\n", "b\r\n", "D")
	f.Fuzz(func(t *testing.T, head, tail, name string) {
		if strings.ContainsAny(name, "\r\n") || strings.TrimSpace(name) == "" {
			t.Skip()
		}
		proposal := []byte(head + "Approved-by:\n" + tail)
		tasks := []byte("- [ ] 1.1 Hold: OPEN-Q proposal awaits owner approval\n")
		p, _, err := ApproveEdits(proposal, nil, tasks, nil, name, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
		if err != nil {
			return // no unfenced header to fill
		}
		if a := approvalOf(p, nil, nil, optInOff); a.State != ApprovalApproved || a.Digest != ApprovalDigest(proposal, nil, nil) {
			t.Fatalf("approval after ApproveEdits = %+v, want approved at %s", a, ApprovalDigest(proposal, nil, nil))
		}
	})
}

func optInOff() bool { return false }

// spec: harness / Judge approvals under the hold-my-beer opt-in
func TestApprovalOfJudgedBy(t *testing.T) {
	// Every proposal below drops both header lines to "# C\n\n\nWhy\n", pinned in TestApprovalDigest as
	// dc711ee07ab1 (printf 'proposal.md 10\n# C\n\n\nWhy\n' | shasum -a 256 | cut -c1-12).
	const (
		current = "dc711ee07ab1"
		judge   = "codex (gpt-6-astra, high)"
	)
	doc := func(approved, judged string) string {
		return "# C\n\nApproved-by:" + approved + "\nJudged-by:" + judged + "\n\nWhy\n"
	}
	fenced := "# C\n\nApproved-by:\n\nWhy\n```\nJudged-by: " + judge + " sha256:" + current + "\n```\n"
	for _, tc := range []struct {
		name, proposal string
		on             bool
		state, who     string // who: the Name the counted line gives
		judged         bool   // Judged: the Judged-by line is the one counted
		judgedBy       string
		reads          int // how often the policy is read: never without a filled Judged-by line
	}{
		{"owner only, on", doc(" Ann (2026-11-26) sha256:"+current, ""), true, ApprovalApproved, "Ann (2026-11-26)", false, "", 0},
		{"owner only, off", doc(" Ann (2026-11-26) sha256:"+current, ""), false, ApprovalApproved, "Ann (2026-11-26)", false, "", 0},
		{"judge only, on", doc("", " "+judge+" sha256:"+current), true, ApprovalJudged, judge, true, judge + " sha256:" + current, 1},
		{"judge only, off", doc("", " "+judge+" sha256:"+current), false, ApprovalUnapproved, "", false, judge + " sha256:" + current, 1},
		{"both, on: owner wins", doc(" Ann (2026-11-26) sha256:"+current, " "+judge+" sha256:"+current), true, ApprovalApproved, "Ann (2026-11-26)", false, judge + " sha256:" + current, 0},
		{"both, off", doc(" Ann (2026-11-26) sha256:"+current, " "+judge+" sha256:"+current), false, ApprovalApproved, "Ann (2026-11-26)", false, judge + " sha256:" + current, 0},
		{"stale judge, on", doc("", " "+judge+" sha256:000000000000"), true, ApprovalStale, judge, true, judge + " sha256:000000000000", 1},
		{"stale judge, off", doc("", " "+judge+" sha256:000000000000"), false, ApprovalUnapproved, "", false, judge + " sha256:000000000000", 1},
		{"unbound judge, on", doc("", " "+judge), true, ApprovalUnbound, judge, true, judge, 1},
		{"unbound judge, off", doc("", " "+judge), false, ApprovalUnapproved, "", false, judge, 1},
		{"fenced judge, on", fenced, true, ApprovalUnapproved, "", false, "", 0},
		{"fenced judge, off", fenced, false, ApprovalUnapproved, "", false, "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reads := 0
			a := approvalOf([]byte(tc.proposal), nil, nil, func() bool { reads++; return tc.on })
			if a.State != tc.state || a.Name != tc.who || a.Judged != tc.judged || a.JudgedBy != tc.judgedBy || reads != tc.reads {
				t.Fatalf("approvalOf = %+v after %d policy reads; want state %s, name %q, judged %v, judged_by %q, %d reads",
					a, reads, tc.state, tc.who, tc.judged, tc.judgedBy, tc.reads)
			}
			if tc.name != "fenced judge, on" && tc.name != "fenced judge, off" && a.Current != current {
				t.Fatalf("current digest %s, want %s", a.Current, current)
			}
		})
	}
}

// spec: harness / Judge approvals under the hold-my-beer opt-in
func TestApprovalDigestIgnoresBothLines(t *testing.T) {
	// Literal oracle: dropping both headers leaves "# C\n\n\nWhy\n", pinned as dc711ee07ab1 in TestApprovalDigest.
	for name, proposal := range map[string]string{
		"both empty":    "# C\n\nApproved-by:\nJudged-by:\n\nWhy\n",
		"judge filled":  "# C\n\nApproved-by:\nJudged-by: codex (gpt-6-astra, high) sha256:dc711ee07ab1\n\nWhy\n",
		"owner filled":  "# C\n\nApproved-by: Ann (2026-11-26) sha256:dc711ee07ab1\nJudged-by:\n\nWhy\n",
		"both filled":   "# C\n\nApproved-by: Ann (2026-11-26)\nJudged-by: codex (gpt-6-astra, high)\n\nWhy\n",
		"judge first":   "# C\n\nJudged-by: codex (gpt-6-astra, high)\nApproved-by:\n\nWhy\n",
		"judge, CRLF":   "# C\r\n\r\nApproved-by:\r\nJudged-by: x\r\n\r\nWhy\r\n",
		"no judge line": "# C\n\nApproved-by:\n\nWhy\n",
	} {
		if got := ApprovalDigest([]byte(proposal), nil, nil); got != "dc711ee07ab1" {
			t.Errorf("%s: digest %s, want dc711ee07ab1", name, got)
		}
	}
	// Only the first unfenced Judged-by: line is dropped: a second one, or a fenced one, is proposal text.
	if got := ApprovalDigest([]byte("# C\n\nApproved-by:\nJudged-by:\n\nWhy\nJudged-by:\n"), nil, nil); got == "dc711ee07ab1" {
		t.Error("a second Judged-by: line was dropped from the digest too")
	}
}

// spec: harness / Judge approvals under the hold-my-beer opt-in
func TestCheckOpenSpecJudgedBy(t *testing.T) {
	t.Setenv("PATH", gitOnlyPath(t)) // git, but no host openspec validating these fixtures
	const (
		proposal = "# Change\n\nApproved-by:\nJudged-by:\n\n## Decisions you are making by approving\n\n- Nothing changes for any user of this fixture.\n\n## Why\n"
		tasks    = "## 1. Tasks\n\n- [ ] 1.1 Do it\n"
		policy   = `{"version":1,"model_tiers":{"frontier":["claude:opus"]},"effort_bands":{"claude":{"high":["high"]},"codex":{"high":["high"]},"gemini":{"high":["high"]}},"cross_provider":true,"hold_my_beer":true}`
	)
	digest := ApprovalDigest([]byte(proposal), nil, nil)
	judged := strings.Replace(proposal, "Judged-by:", "Judged-by: codex (gpt-6-astra, high) sha256:"+digest, 1)
	both := strings.Replace(judged, "Approved-by:", "Approved-by: Ann (2026-11-26) sha256:"+digest, 1)
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	writeRepoFile(t, repo, "openspec/config.yaml", "schema: spec-driven\n")
	for id, body := range map[string]string{"judged": judged, "both": both, "owner": strings.Replace(proposal, "Approved-by:", "Approved-by: Ann (2026-11-26) sha256:"+digest, 1)} {
		writeRepoFile(t, repo, "openspec/changes/"+id+"/proposal.md", body)
		writeRepoFile(t, repo, "openspec/changes/"+id+"/tasks.md", tasks)
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "judge")

	out, code, err := CheckOpenSpec(context.Background(), repo)
	if code != 1 || err == nil || err.Error() != "judged approval without hold_my_beer" {
		t.Fatalf("opt-in off: code=%d err=%v, want exit 1 naming the missing opt-in; out=%s", code, err, out)
	}
	for _, id := range []string{"judged", "both"} {
		want := "openspec/changes/" + id + "/proposal.md: judged approval without hold_my_beer (Judged-by: is filled, but .agents/review-policy.json does not set \"hold_my_beer\": true); remove the line or have the owner approve\n"
		if !strings.Contains(out, want) {
			t.Errorf("opt-in off: missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "changes/owner/") {
		t.Errorf("opt-in off: the owner-only change is reported:\n%s", out)
	}

	writeRepoFile(t, repo, ".agents/review-policy.json", policy)
	if out, code, err = CheckOpenSpec(context.Background(), repo); code != 0 || err != nil {
		t.Fatalf("opt-in on: code=%d err=%v out=%s", code, err, out)
	}
	changes, err := ScanOpenSpecQueue(repo)
	if err != nil {
		t.Fatal(err)
	}
	queue, _ := FormatOpenSpecQueue(changes)
	for _, want := range []string{
		"judged " + strings.Repeat(" ", 36) + "0/1  judged by codex (gpt-6-astra, high) sha256:" + digest + ", not owner-approved\n",
		"both " + strings.Repeat(" ", 38) + "0/1  approved sha256:" + digest + "\n",
	} {
		if !strings.Contains(queue, want) {
			t.Errorf("queue missing %q:\n%s", want, queue)
		}
	}

	// With the opt-in on, a judged approval goes stale on the same digest rule as an owner's.
	writeRepoFile(t, repo, "openspec/changes/judged/proposal.md", judged+"\nOne more line.\n")
	out, code, err = CheckOpenSpec(context.Background(), repo)
	now := ApprovalDigest([]byte(judged+"\nOne more line.\n"), nil, nil)
	want := "openspec/changes/judged/proposal.md: judged approval sha256:" + digest + " is stale; proposal.md changed since (uncommitted); re-approve with sha256:" + now + "\n"
	if code != 1 || err == nil || !strings.Contains(out, want) {
		t.Fatalf("stale judged: code=%d err=%v, want exit 1 with %q; out=%s", code, err, want, out)
	}
}

// gitOnlyPath is a PATH holding only a link to git, so a test can hide a host openspec while keeping git.
func gitOnlyPath(t *testing.T) string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	if err := os.Symlink(git, filepath.Join(dir, "git")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestCheckOpenSpecUnnamedApproval: an Approved-by: carrying only the current digest names no approver, so spec-check
// exits 1 naming it and the queue labels it unnamed, never approved (#623 D3).
//
// spec: harness / OpenSpec queue and stray Hold detection
func TestCheckOpenSpecUnnamedApproval(t *testing.T) {
	t.Setenv("PATH", gitOnlyPath(t))
	const (
		proposal = "# Change\n\nApproved-by:\n\n## Decisions you are making by approving\n\n- Nothing changes for any user of this fixture.\n\n## Why\n"
		tasks    = "## 1. Tasks\n\n- [ ] 1.1 Do it\n"
	)
	digest := ApprovalDigest([]byte(proposal), nil, nil)
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	writeRepoFile(t, repo, "openspec/config.yaml", "schema: spec-driven\n")
	writeRepoFile(t, repo, "openspec/changes/nameless/tasks.md", tasks)
	writeRepoFile(t, repo, "openspec/changes/nameless/proposal.md", strings.Replace(proposal, "Approved-by:", "Approved-by: sha256:"+digest, 1))
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "nameless")

	out, code, err := CheckOpenSpec(context.Background(), repo)
	if code != 1 || err == nil {
		t.Fatalf("nameless approval: code=%d err=%v, want exit 1; out=%s", code, err, out)
	}
	want := "openspec/changes/nameless/proposal.md: approval unnamed (Approved-by: names no approver); re-approve as Approved-by: <name> (<YYYY-MM-DD>) sha256:" + digest + "\n"
	if !strings.Contains(out, want) {
		t.Errorf("missing %q in:\n%s", want, out)
	}
	changes, err := ScanOpenSpecQueue(repo)
	if err != nil {
		t.Fatal(err)
	}
	queue, _ := FormatOpenSpecQueue(changes)
	if !strings.Contains(queue, "approval unnamed") || strings.Contains(queue, "approved sha256:") {
		t.Errorf("queue must label the change unnamed and never approved:\n%s", queue)
	}
	if !strings.Contains(queue, "digest   sha256:"+digest+" is the current digest to approve with") {
		t.Errorf("queue must print the digest to approve with:\n%s", queue)
	}
}
