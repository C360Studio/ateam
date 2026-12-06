package bootstrap

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGateGH answers the three reads gate-files.sh makes, from files in $FAKE_GH_DIR.
// A <key>.then file is served from the second call on.
const fakeGateGH = `#!/bin/sh
d="$FAKE_GH_DIR"
case "$*" in
  "api repos/{owner}/{repo}/pulls/7") key=pull ;;
  "api --paginate repos/{owner}/{repo}/pulls/7/files?per_page=100") key=files ;;
  "pr view 7 --json labels --jq "*) key=labels ;;
  "api --paginate repos/{owner}/{repo}/issues/7/comments?per_page=100") key=comments ;;
  *) echo "fake gh: unexpected call: $*" >&2; exit 3 ;;
esac
echo "$*" >> "$d/$key.calls"
if [ -e "$d/$key.fail" ]; then
  # An empty .fail fails every call; one holding n fails the next n calls,
  # printing a partial page first as a failed --paginate run can (#441).
  n=$(cat "$d/$key.fail")
  if [ -z "$n" ] || [ "$n" -gt 0 ]; then
    [ -n "$n" ] && echo $((n - 1)) > "$d/$key.fail"
    printf '[{"filename":"partial/page.md"}]'
    echo "gh: Server Error: Sorry, this diff is temporarily unavailable due to heavy server load. (HTTP 500)" >&2
    exit 1
  fi
fi
cat "$d/$key.txt"
# A .then file replaces .txt after this answer: a forge that catches up (#593).
[ -e "$d/$key.then" ] && mv "$d/$key.then" "$d/$key.txt"
exit 0
`

// gateCalls fails unless the fake forge served key exactly want times (#441).
func gateCalls(t *testing.T, d, key string, want int) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(d, key+".calls"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(b), "\n"); got != want {
		t.Fatalf("read %s attempted %d times, want %d:\n%s", key, got, want, b)
	}
}

// gateHead is the live head of the fake pull request; gateOld is an earlier commit (#319).
const (
	gateHead = "0123456789abcdef0123456789abcdef01234567"
	gateOld  = "fedcba9876543210fedcba9876543210fedcba98"
)

// approvalAt renders issue comments, oldest first, each body "gate-change-approved: <sha>" or the raw text.
func approvalAt(t *testing.T, bodies ...string) string {
	t.Helper()
	cs := make([]map[string]string, len(bodies))
	for i, b := range bodies {
		if strings.Trim(b, "0123456789abcdef") == "" {
			b = "gate-change-approved: " + b
		}
		cs[i] = map[string]string{"body": b}
	}
	out, err := json.Marshal(cs)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

type gateFile struct {
	Filename         string `json:"filename"`
	PreviousFilename string `json:"previous_filename,omitempty"`
}

// gatePages renders files as GitHub's paginated listing: one JSON array per page of 100.
func gatePages(t *testing.T, files []gateFile) string {
	t.Helper()
	var b strings.Builder
	for start := 0; start < len(files) || start == 0; start += 100 {
		end := min(start+100, len(files))
		page, err := json.Marshal(files[start:end])
		if err != nil {
			t.Fatal(err)
		}
		b.Write(page)
		if end == len(files) {
			break
		}
	}
	return b.String()
}

func names(paths ...string) []gateFile {
	out := make([]gateFile, len(paths))
	for i, p := range paths {
		out[i] = gateFile{Filename: p}
	}
	return out
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge gate and CI workflow enforcement
// spec: harness / Gate verdicts are bound to the event head
func TestGateFilesCheck(t *testing.T) {
	// #140: a pull request touching a gate file fails until it carries the owner label,
	// and an incomplete or malformed file list never reads as "no gate file".
	many := make([]gateFile, 0, 301)
	for i := range 300 {
		many = append(many, gateFile{Filename: fmt.Sprintf("docs/n%03d.md", i)})
	}
	many = append(many, gateFile{Filename: "scripts/merge-check.sh"})
	for _, tc := range []struct {
		name     string
		files    []gateFile
		reported int // changed_files; -1 means len(files)
		raw      string
		labels   string
		comments string // issue comments JSON; empty means none
		failRead string
		failN    string // .fail contents: "" fails every attempt, "2" fails two
		calls    int    // when set, the failRead read's attempts
		head     string // the event head passed as the second argument
		live     string // the forge's head on the first pull read; empty means gateHead
		pullRead int    // when set, the pull read's attempts
		wantCode int
		wantOut  string
		notOut   string
	}{
		{name: "no gate file", files: names("README.md", "internal/state/state.go"), reported: -1, wantOut: "touches no gate file at " + gateHead},
		{name: "event head matches", files: names("README.md"), reported: -1, head: gateHead, pullRead: 1, wantOut: "touches no gate file at " + gateHead},
		{name: "forge never reaches the event head", files: names("README.md"), reported: -1, head: gateOld, pullRead: 4, wantCode: 2, wantOut: "is at head " + gateHead + ", not " + gateOld, notOut: "ok:"},
		{name: "forge catches up with the event head", files: names("scripts/gate-files.sh"), reported: -1, head: gateHead, live: gateOld, pullRead: 2, wantCode: 1, wantOut: "touches gate files at " + gateHead},
		{name: "event head not a full sha", files: names("README.md"), reported: -1, head: gateHead[:7], wantCode: 2, wantOut: "not a full lowercase 40-hex commit sha", notOut: "ok:"},
		{name: "policy file without label", files: names("internal/state/state.go", ".agents/review-policy.json"), reported: -1, labels: "bug\n", wantCode: 1, wantOut: "waits for the owner"},
		{name: "workflow without label", files: names(".github/workflows/ci.yml"), reported: -1, wantCode: 1, wantOut: ".github/workflows/ci.yml"},
		{name: "gitea workflow without label", files: names(".gitea/workflows/ci.yml"), reported: -1, wantCode: 1, wantOut: ".gitea/workflows/ci.yml"},
		{name: "review package without label", files: names("internal/review/compare.go"), reported: -1, wantCode: 1, wantOut: "internal/review/compare.go"},
		{name: "merge check command entry without label", files: names("internal/review/gatecmd/gatecmd.go"), reported: -1, wantCode: 1, wantOut: "internal/review/gatecmd/gatecmd.go"},
		{name: "host manifest without label", files: names(".agents/hosts/herdr.toml"), reported: -1, wantCode: 1, wantOut: ".agents/hosts/herdr.toml"},
		// #607: the Taskfile decides which gates Required runs, and review.go routes `review gate`.
		{name: "taskfile without label", files: names("Taskfile.yml"), reported: -1, wantCode: 1, wantOut: "Taskfile.yml"},
		{name: "review gate dispatch without label", files: names("cmd/ateam/review.go"), reported: -1, wantCode: 1, wantOut: "cmd/ateam/review.go"},
		{name: "names beside the taskfile and review.go are not gate files", files: names("Taskfile.yml.bak", "ui/Taskfile.yml", "cmd/ateam/review_test.go", "cmd/ateam/reviewlaunch.go"), reported: -1, wantOut: "touches no gate file"},
		{name: "this script without label", files: names("scripts/gate-files.sh"), reported: -1, wantCode: 1, wantOut: "scripts/gate-files.sh"},
		{name: "renamed away from a gate path", files: []gateFile{{Filename: "scripts/old-check.sh", PreviousFilename: "scripts/merge-check.sh"}}, reported: -1, wantCode: 1, wantOut: "scripts/merge-check.sh"},
		{name: "gate file on a later page", files: many, reported: -1, wantCode: 1, wantOut: "scripts/merge-check.sh"},
		{name: "listing cut short", files: many[:300], reported: 301, wantCode: 2, wantOut: "incomplete"},
		{name: "pages not lists of files", raw: `{"message":"oops"}`, reported: 1, wantCode: 2, wantOut: "not a list of files"},
		{name: "gate file with owner label", files: names("scripts/merge-check.sh"), reported: -1, labels: "bug\ngate-change-approved\n", comments: approvalAt(t, gateHead), wantOut: "approved at " + gateHead},
		{name: "approval at a short head prefix", files: names("scripts/merge-check.sh"), reported: -1, labels: "gate-change-approved\n", comments: approvalAt(t, "  gate-change-approved: "+strings.ToUpper(gateHead[:7])+" for #319"), wantOut: "approved at " + gateHead},
		{name: "approval at an older commit", files: names("scripts/merge-check.sh"), reported: -1, labels: "gate-change-approved\n", comments: approvalAt(t, gateOld), wantCode: 1, wantOut: "covers " + gateOld + ", not head " + gateHead},
		{name: "a newer approval for an older commit revokes", files: names("scripts/merge-check.sh"), reported: -1, labels: "gate-change-approved\n", comments: approvalAt(t, gateHead, "reviewed-by: codex (m, high)", gateOld[:7]), wantCode: 1, wantOut: "covers " + gateOld[:7]},
		{name: "label without an approval comment", files: names("scripts/merge-check.sh"), reported: -1, labels: "gate-change-approved\n", comments: approvalAt(t, "LGTM", "gate-change-approved: "+gateHead[:6]), wantCode: 1, wantOut: "no 'gate-change-approved: <sha>' comment"},
		{name: "approval comment without the label", files: names("scripts/merge-check.sh"), reported: -1, comments: approvalAt(t, gateHead), wantCode: 1, wantOut: "waits for the owner"},
		{name: "approval comment on a later page", files: names("scripts/merge-check.sh"), reported: -1, labels: "gate-change-approved\n", comments: approvalAt(t, "old") + approvalAt(t, gateHead), wantOut: "approved at " + gateHead},
		{name: "comments not a list", files: names("scripts/merge-check.sh"), reported: -1, labels: "gate-change-approved\n", comments: `{"message":"oops"}`, wantCode: 2, wantOut: "not a list of comments"},
		{name: "comments read fails", files: names("scripts/merge-check.sh"), reported: -1, labels: "gate-change-approved\n", failRead: "comments", wantCode: 2, wantOut: "could not read the comments"},
		{name: "label name must match exactly", files: names("scripts/merge-check.sh"), reported: -1, labels: "not-gate-change-approved\n", wantCode: 1, wantOut: "waits for the owner"},
		{name: "pull read fails", files: names("README.md"), reported: -1, failRead: "pull", wantCode: 2, wantOut: "could not read pull request"},
		{name: "files read fails", files: names("README.md"), reported: -1, failRead: "files", calls: 4, wantCode: 2, wantOut: "could not read the changed files"},
		{name: "files read fails twice then answers", files: names("README.md"), reported: -1, failRead: "files", failN: "2", calls: 3, wantOut: "touches no gate file"},
		{name: "a retried read keeps its verdict", files: names("scripts/merge-check.sh"), reported: -1, labels: "gate-change-approved\n", comments: approvalAt(t, gateOld), failRead: "comments", failN: "3", calls: 4, wantCode: 1, wantOut: "covers " + gateOld},
		{name: "labels read fails", files: names("internal/review/x.go"), reported: -1, failRead: "labels", wantCode: 2, wantOut: "could not read the labels"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := t.TempDir()
			reported := tc.reported
			if reported < 0 {
				reported = len(tc.files)
			}
			pages := tc.raw
			if pages == "" {
				pages = gatePages(t, tc.files)
			}
			comments := tc.comments
			if comments == "" {
				comments = "[]"
			}
			live := tc.live
			if live == "" {
				live = gateHead
			} else if err := os.WriteFile(filepath.Join(d, "pull.then"), fmt.Appendf(nil, `{"number":7,"changed_files":%d,"head":{"sha":%q}}`, reported, gateHead), 0o644); err != nil {
				t.Fatal(err)
			}
			for name, body := range map[string]string{
				"pull.txt":     fmt.Sprintf(`{"number":7,"changed_files":%d,"head":{"sha":%q}}`, reported, live),
				"files.txt":    pages,
				"labels.txt":   tc.labels,
				"comments.txt": comments,
			} {
				if err := os.WriteFile(filepath.Join(d, name), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.failRead != "" {
				if err := os.WriteFile(filepath.Join(d, tc.failRead+".fail"), []byte(tc.failN), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{"7"}
			if tc.head != "" {
				args = append(args, tc.head)
			}
			root := copyScript(t, "gate-files.sh")
			cmd := exec.Command(filepath.Join(root, "scripts", "gate-files.sh"), args...)
			cmd.Env = fakeBin(t, map[string]string{"gh": fakeGateGH}, "FAKE_GH_DIR="+d, "ATEAM_GATE_RETRY_WAITS=0 0 0")
			out, err := cmd.CombinedOutput()
			code := 0
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.wantCode || !strings.Contains(string(out), tc.wantOut) || (tc.notOut != "" && strings.Contains(string(out), tc.notOut)) {
				t.Fatalf("gate-files.sh exit %d, want %d with %q and without %q:\n%s", code, tc.wantCode, tc.wantOut, tc.notOut, out)
			}
			if tc.calls > 0 {
				gateCalls(t, d, tc.failRead, tc.calls)
			}
			if tc.pullRead > 0 {
				gateCalls(t, d, "pull", tc.pullRead)
			}
		})
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge gate and CI workflow enforcement
// spec: harness / Merge gate judges only the default branch
func TestGateFilesWorkflowTrigger(t *testing.T) {
	// #360: the gate-files workflow runs on pull_request, never pull_request_target,
	// which GitHub's default event policy blocks in public repositories; it checks
	// out no head ref and holds no write permission, and the merge-check job still
	// builds and runs from the base commit (#140). #143: the Gitea twins hold to the same.
	// #466: both list edited, so retargeting a pull request's base reruns the check.
	// #604: both run for the default branch only, so no pass earned on another
	// base stands at the head after a retarget to main.
	for _, forge := range []string{".github", ".gitea"} {
		data, err := os.ReadFile(filepath.Join(repoRoot(t), forge, "workflows", "gate-files.yml"))
		if err != nil {
			t.Fatal(err)
		}
		wf := string(data)
		for _, want := range []string{"\non:\n  pull_request:\n", "\n    branches: [main]\n", "    types: [opened, synchronize, reopened, ready_for_review, labeled, unlabeled, edited]\n", "runs-on: ubuntu-24.04", "persist-credentials: false", "HEAD_SHA: ${{ github.event.pull_request.head.sha }}\n        run: scripts/gate-files.sh \"$PR_NUMBER\" \"$HEAD_SHA\"\n", "  contents: read\n  pull-requests: read\n"} {
			if !strings.Contains(wf, want) {
				t.Fatalf("%s gate-files.yml lacks %q", forge, want)
			}
		}
		// #257: on Gitea, skipped on a WIP pull request except on label_updated or
		// label_cleared, Gitea's actions for adding and removing a label.
		if forge == ".gitea" && !strings.Contains(wf, "    name: ${{ github.event.pull_request.draft && github.event.action != 'label_updated' && github.event.action != 'label_cleared' && 'Gate files (draft, skipped)' || 'Gate files' }}\n    if: ${{ !github.event.pull_request.draft || github.event.action == 'label_updated' || github.event.action == 'label_cleared' }}\n") {
			t.Fatalf("%s gate-files.yml: the job must skip a WIP pull request under a non-required name except on label_updated and label_cleared (#257)", forge)
		}
		// #250: on GitHub, skipped and renamed on a draft except when a label is
		// removed, so revoking gate-change-approved replaces an earlier pass at the
		// same head. The Gitea twin is checked against it.
		if forge == ".github" && !strings.Contains(wf, "    name: ${{ github.event.pull_request.draft && github.event.action != 'unlabeled' && 'Gate files (draft, skipped)' || 'Gate files' }}\n    if: ${{ !github.event.pull_request.draft || github.event.action == 'unlabeled' }}\n") {
			t.Fatalf("%s gate-files.yml: the job must skip a draft under a non-required name, except on unlabeled (#250)", forge)
		}
		for _, banned := range []string{"pull_request.head.ref", "pull_request.head.repo", "head_ref", "ref:", "write", "pull_request_target:"} {
			if strings.Contains(wf, banned) {
				t.Fatalf("%s gate-files.yml contains %q: it must not run on pull_request_target, check out a head ref, or write", forge, banned)
			}
		}
		mc, err := os.ReadFile(filepath.Join(repoRoot(t), forge, "workflows", "merge-check.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if job := string(mc); !strings.Contains(job, "ref: ${{ github.event.pull_request.base.sha }}") || strings.Contains(job, "pull_request.head") {
			t.Fatalf("%s merge-check.yml must check out the base commit, not the pull request:\n%s", forge, job)
		}
	}
}

// spec: openspec/specs/harness/spec.md#Requirement: Merge gate and CI workflow enforcement
func TestGiteaWorkflowsTwinGitHub(t *testing.T) {
	// #143: each Gitea workflow is the GitHub one except the merge-check step's
	// credentials and contexts (#255) or the forge and token (Gitea's gate files), so a
	// change to one that misses the other fails here. #257: both forges skip
	// and rename draft jobs, but Gitea 28.x takes edited (leaving WIP: is an
	// edit) and reports label changes as label_updated, not unlabeled.
	type swap struct{ github, gitea string }
	for _, tc := range []struct {
		file  string
		swaps []swap
	}{
		{"ci.yml", []swap{
			{"    types: [opened, synchronize, reopened, ready_for_review]\n",
				"    types: [opened, synchronize, reopened, ready_for_review, edited]\n"},
			{"  # On a draft every job is skipped and renamed, so a draft head carries no check\n  # run named Required (GitHub counts a skipped one as passing, #250). A skipped\n  # job's name is not evaluated: the draft check run shows the raw expression.\n  # The Gitea twin does the same for a WIP: title and needs Gitea 28.x (#257).\n",
				"  # On a WIP pull request every job is skipped and renamed (Gitea sets draft from\n  # the WIP: prefix). Gitea counts a skipped status as passing, and a WIP run\n  # rerun after the PR is ready skips again from its saved event, so a skipped\n  # job must never post under a required name. Leaving WIP: is an edited event.\n  # Needs Gitea 28.x: older Gitea evaluates neither name: nor a compound\n  # always() (#257).\n"},
		}},
		{"merge-check.yml", []swap{
			{"      pull-requests: read\n      # The head's Merge check check run (#359).\n      checks: read\n    outputs:\n",
				"      pull-requests: read\n    outputs:\n"},
			{"          GH_TOKEN: ${{ github.token }}\n          GH_REPO: ${{ github.repository }}\n          PR_NUMBER: ${{ github.event.pull_request.number }}\n        run: |\n",
				"          GITEA_TOKEN: ${{ github.token }}\n          PR_NUMBER: ${{ github.event.pull_request.number }}\n        run: |\n"},
			{"          # Every check the main ruleset must require, so dropping one fails here.\n          ATEAM_REQUIRED_CHECKS: Required,Merge check,Gate files\n          GH_TOKEN: ${{ github.token }}\n          GH_REPO: ${{ github.repository }}\n",
				"          # Every context main's branch protection must require, so dropping one\n          # fails here.\n          ATEAM_REQUIRED_CHECKS: CI / Required (pull_request),Merge check / Merge check (pull_request),Gate files / Gate files (pull_request)\n" +
					"          # Gitea: the job token only, no extra secret. It cannot read the branch\n" +
					"          # protection rule, so the up-to-date setting prints strict=unverified.\n" +
					"          GITEA_TOKEN: ${{ github.token }}\n"},
			{"  # Skipped and renamed on a draft, so a draft head carries no check run named\n  # Merge check for GitHub to count as passing (#250).\n",
				"  # Skipped and renamed on a WIP pull request (Gitea sets draft from the WIP:\n  # prefix), so a rerun of a WIP run never posts a skipped Merge check, which\n  # Gitea counts as passing; leaving WIP: is an edited event (#257).\n"},
		}},
		{"gate-files.yml", []swap{
			{"          GH_TOKEN: ${{ github.token }}\n          GH_REPO: ${{ github.repository }}\n",
				"          ATEAM_FORGE: gitea\n          GITEA_TOKEN: ${{ github.token }}\n"},
			{"# pull_request, not pull_request_target (#360): GitHub's default event policy\n# blocks pull_request_target in public repositories from 2026-12-02. So this\n",
				"# pull_request, not pull_request_target (#360), as in the GitHub twin\n# .github/workflows/gate-files.yml (#143). So this\n"},
			{"pull request is the control. It stays fail-closed on the name: the main\n# ruleset requires a check named Gate files, so a pull request that deletes the\n",
				"pull request is the control. It stays fail-closed on the name: branch\n# protection requires Gate files / Gate files (pull_request), so one that deletes the\n"},
			{"    # Skipped and renamed on a draft, so a draft head carries no Gate files check\n    # run for GitHub to count as passing (#250). Removing a label still runs it\n    # on a draft, so revoking gate-change-approved replaces an earlier pass at\n    # the same head before the PR can be marked ready again.\n    name: ${{ github.event.pull_request.draft && github.event.action != 'unlabeled' && 'Gate files (draft, skipped)' || 'Gate files' }}\n    if: ${{ !github.event.pull_request.draft || github.event.action == 'unlabeled' }}\n",
				"    # Skipped and renamed on a WIP pull request, so a rerun of a WIP run never\n    # posts a skipped Gate files status; a label change still runs it under its\n    # required name: Gitea reports adding and removing a label as label_updated\n    # (label_cleared for all), so revoking gate-change-approved fails it (#257).\n    name: ${{ github.event.pull_request.draft && github.event.action != 'label_updated' && github.event.action != 'label_cleared' && 'Gate files (draft, skipped)' || 'Gate files' }}\n    if: ${{ !github.event.pull_request.draft || github.event.action == 'label_updated' || github.event.action == 'label_cleared' }}\n"},
		}},
	} {
		gh, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", tc.file))
		if err != nil {
			t.Fatal(err)
		}
		gt, err := os.ReadFile(filepath.Join(repoRoot(t), ".gitea", "workflows", tc.file))
		if err != nil {
			t.Fatal(err)
		}
		want := string(gh)
		for _, sw := range tc.swaps {
			if !strings.Contains(want, sw.github) {
				t.Errorf(".github/workflows/%s lacks %q", tc.file, sw.github)
			}
			want = strings.Replace(want, sw.github, sw.gitea, 1)
		}
		if string(gt) != want {
			t.Errorf(".gitea/workflows/%s is not .github/workflows/%s with only the Gitea lines changed", tc.file, tc.file)
		}
	}
	gt, err := os.ReadFile(filepath.Join(repoRoot(t), ".gitea", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if v := ciWorkflowViolations(t, gt); len(v) > 0 {
		t.Fatalf(".gitea/workflows/ci.yml violations:\n- %s", strings.Join(v, "\n- "))
	}
}

// fakeGateCurl answers gate-files.sh's Gitea reads from files in $FAKE_GH_DIR:
// pull.txt, files-<page>.txt (an empty list past the last page), labels in pull.txt.
// The token must arrive on stdin as a header, never in argv.
const fakeGateCurl = `#!/bin/sh
d="$FAKE_GH_DIR"
for a in "$@"; do url=$a; done
case "$*" in *gitea-test-token*) echo "fake curl: the token is in argv" >&2; exit 3 ;; esac
case "$*" in *"-H @-"*) headers=$(cat) ;; *) headers= ;; esac
case "$headers" in *"Authorization: token gitea-test-token"*) ;; *) echo "curl: (22) 401" >&2; exit 22 ;; esac
case "$url" in
  "https://gitea.example.test/api/v1/repos/acme/widgets/pulls/7") key=pull ;;
  "https://gitea.example.test/api/v1/repos/acme/widgets/pulls/7/files?page="*"&limit=50")
    p=${url#*page=}; p=${p%%&*}; key=files-$p
    [ -e "$d/$key.txt" ] || { echo '[]'; exit 0; } ;;
  "https://gitea.example.test/api/v1/repos/acme/widgets/issues/7/comments") key=comments ;;
  *) echo "fake curl: unexpected call: $*" >&2; exit 3 ;;
esac
echo "$url" >> "$d/$key.calls"
if [ -e "$d/$key.fail" ]; then
  n=$(cat "$d/$key.fail")
  if [ -z "$n" ] || [ "$n" -gt 0 ]; then
    [ -n "$n" ] && echo $((n - 1)) > "$d/$key.fail"
    echo "curl: (22) The requested URL returned error: 500" >&2
    exit 22
  fi
fi
cat "$d/$key.txt"
# A .then file replaces .txt after this answer: a forge that catches up (#593).
[ -e "$d/$key.then" ] && mv "$d/$key.then" "$d/$key.txt"
exit 0
`

// spec: openspec/specs/harness/spec.md#Requirement: Merge gate and CI workflow enforcement
// spec: harness / Gate verdicts are bound to the event head
func TestGateFilesCheckGitea(t *testing.T) {
	// #143: on Gitea the same rule reads the API with curl, every page of the
	// file list, and the labels from the pull request itself.
	many := make([]gateFile, 0, 121)
	for i := range 120 {
		many = append(many, gateFile{Filename: fmt.Sprintf("docs/n%03d.md", i)})
	}
	many = append(many, gateFile{Filename: ".gitea/workflows/ci.yml"})
	for _, tc := range []struct {
		name     string
		files    []gateFile
		reported int // changed_files; -1 means len(files)
		labels   []string
		comments string // issue comments JSON; empty means none
		failRead string
		failN    string // .fail contents: "" fails every attempt, "2" fails two
		calls    int    // when set, the failRead read's attempts
		head     string // the event head passed as the second argument
		live     string // the forge's head on the first pull read; empty means gateHead
		pullRead int    // when set, the pull read's attempts
		wantCode int
		wantOut  string
		notOut   string
	}{
		{name: "no gate file", files: names("README.md", "internal/state/state.go"), reported: -1, wantOut: "touches no gate file at " + gateHead},
		{name: "forge never reaches the event head", files: names("README.md"), reported: -1, head: gateOld, pullRead: 4, wantCode: 2, wantOut: "is at head " + gateHead + ", not " + gateOld, notOut: "ok:"},
		{name: "forge catches up with the event head", files: names(".gitea/workflows/ci.yml"), reported: -1, head: gateHead, live: gateOld, pullRead: 2, wantCode: 1, wantOut: "touches gate files at " + gateHead},
		{name: "gitea workflow without label", files: names(".gitea/workflows/gate-files.yml"), reported: -1, labels: []string{"bug"}, wantCode: 1, wantOut: ".gitea/workflows/gate-files.yml"},
		{name: "taskfile without label", files: names("Taskfile.yml"), reported: -1, wantCode: 1, wantOut: "Taskfile.yml"},
		{name: "gate file on a later page", files: many, reported: -1, wantCode: 1, wantOut: ".gitea/workflows/ci.yml"},
		{name: "listing cut short", files: many[:100], reported: 121, wantCode: 2, wantOut: "incomplete"},
		{name: "gate file with owner label", files: names("internal/review/gate.go"), reported: -1, labels: []string{"gate-change-approved"}, comments: approvalAt(t, gateHead), wantOut: "approved at " + gateHead},
		{name: "approval at an older commit", files: names("internal/review/gate.go"), reported: -1, labels: []string{"gate-change-approved"}, comments: approvalAt(t, gateOld), wantCode: 1, wantOut: "covers " + gateOld + ", not head " + gateHead},
		{name: "label without an approval comment", files: names("internal/review/gate.go"), reported: -1, labels: []string{"gate-change-approved"}, wantCode: 1, wantOut: "no 'gate-change-approved: <sha>' comment"},
		{name: "comments read fails", files: names("internal/review/gate.go"), reported: -1, labels: []string{"gate-change-approved"}, failRead: "comments", wantCode: 2, wantOut: "could not read the comments"},
		{name: "pull read fails", files: names("README.md"), reported: -1, failRead: "pull", wantCode: 2, wantOut: "could not read pull request"},
		{name: "files read fails", files: names("README.md"), reported: -1, failRead: "files-1", calls: 4, wantCode: 2, wantOut: "could not read the changed files"},
		{name: "a later files page fails twice then answers", files: many, reported: -1, failRead: "files-2", failN: "2", calls: 3, wantCode: 1, wantOut: ".gitea/workflows/ci.yml"},
		{name: "pull read fails three times then answers", files: names("README.md"), reported: -1, failRead: "pull", failN: "3", calls: 4, wantOut: "touches no gate file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := t.TempDir()
			reported := tc.reported
			if reported < 0 {
				reported = len(tc.files)
			}
			labels := make([]map[string]string, len(tc.labels))
			for i, l := range tc.labels {
				labels[i] = map[string]string{"name": l}
			}
			pullAt := func(head string) string {
				b, err := json.Marshal(map[string]any{"number": 7, "changed_files": reported, "labels": labels, "head": map[string]string{"sha": head}})
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			write := func(name, body string) {
				if err := os.WriteFile(filepath.Join(d, name), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.live != "" {
				write("pull.txt", pullAt(tc.live))
				write("pull.then", pullAt(gateHead))
			} else {
				write("pull.txt", pullAt(gateHead))
			}
			comments := tc.comments
			if comments == "" {
				comments = "[]"
			}
			write("comments.txt", comments)
			for page := 0; page*50 < len(tc.files); page++ {
				write(fmt.Sprintf("files-%d.txt", page+1), gatePages(t, tc.files[page*50:min(page*50+50, len(tc.files))]))
			}
			if tc.failRead != "" {
				write(tc.failRead+".fail", tc.failN)
			}
			args := []string{"7"}
			if tc.head != "" {
				args = append(args, tc.head)
			}
			root := copyScript(t, "gate-files.sh")
			cmd := exec.Command(filepath.Join(root, "scripts", "gate-files.sh"), args...)
			cmd.Env = fakeBin(t, map[string]string{"curl": fakeGateCurl, "gh": "#!/bin/sh\necho 'gh must not run on Gitea' >&2; exit 3\n"},
				"FAKE_GH_DIR="+d, "ATEAM_GATE_RETRY_WAITS=0 0 0", "ATEAM_FORGE=gitea", "GITHUB_SERVER_URL=https://gitea.example.test/", "GITHUB_REPOSITORY=acme/widgets", "GITEA_TOKEN=gitea-test-token")
			out, err := cmd.CombinedOutput()
			code := 0
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.wantCode || !strings.Contains(string(out), tc.wantOut) || (tc.notOut != "" && strings.Contains(string(out), tc.notOut)) {
				t.Fatalf("gate-files.sh exit %d, want %d with %q and without %q:\n%s", code, tc.wantCode, tc.wantOut, tc.notOut, out)
			}
			if tc.calls > 0 {
				gateCalls(t, d, tc.failRead, tc.calls)
			}
			if tc.pullRead > 0 {
				gateCalls(t, d, "pull", tc.pullRead)
			}
		})
	}
}

// spec: harness / Gate reads retry transient forge failures
func TestProbeStepPrintsGateOutput(t *testing.T) {
	// #441: under the step's bash -e a bare out=$(…) ended the step before the
	// gate's "unavailable" line reached the log. Run each forge's probe step as
	// Actions does and check the line is printed and the status kept.
	for _, forge := range []string{".github", ".gitea"} {
		data, err := os.ReadFile(filepath.Join(repoRoot(t), forge, "workflows", "merge-check.yml"))
		if err != nil {
			t.Fatal(err)
		}
		wf, err := parseCIWorkflowYAML(data)
		if err != nil {
			t.Fatal(err)
		}
		var run string
		for _, st := range wf.Jobs["awaiting"].Steps {
			if st.ID == "probe" {
				run = st.Run
			}
		}
		if run == "" {
			t.Fatalf("%s merge-check.yml: no probe step", forge)
		}
		for _, tc := range []struct {
			name, gate, output string
			code               int
		}{
			{name: "unavailable", gate: "echo 'merge-check: unavailable: the read of x failed'; exit 2", code: 2},
			{name: "answer", gate: "echo 'merge-check: forge=github'; echo awaiting=true", output: "awaiting=true\n"},
		} {
			dir := t.TempDir()
			ateam := filepath.Join(dir, "ateam")
			if err := os.WriteFile(ateam, []byte("#!/bin/sh\n"+tc.gate+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			outputs := filepath.Join(dir, "output")
			cmd := exec.Command("bash", "-e", "-c", run)
			cmd.Env = append(os.Environ(), "ATEAM="+ateam, "PR_NUMBER=7", "GITHUB_OUTPUT="+outputs)
			out, err := cmd.CombinedOutput()
			code := 0
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			first := strings.SplitN(tc.gate, "'", 3)[1]
			got, _ := os.ReadFile(outputs)
			if code != tc.code || !strings.Contains(string(out), first) || string(got) != tc.output {
				t.Errorf("%s probe %s: exit %d (want %d), GITHUB_OUTPUT %q (want %q), log:\n%s", forge, tc.name, code, tc.code, got, tc.output, out)
			}
		}
	}
}

// spec: harness / One gate-file list
func TestGateFileListParity(t *testing.T) {
	// #607: scripts/gate-files.sh holds the one machine-read list; every rule text that names the gate files
	// must name the same set, so adding a gate file to one and not the others fails here.
	root := repoRoot(t)
	read := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// between returns the text after the first from and before the next to, failing when either is missing.
	between := func(name, s, from, to string) string {
		t.Helper()
		_, after, ok := strings.Cut(s, from)
		if !ok {
			t.Fatalf("%s: %q not found", name, from)
		}
		part, _, ok := strings.Cut(after, to)
		if !ok {
			t.Fatalf("%s: %q not found after %q", name, to, from)
		}
		return part
	}
	// paths returns the backticked words in s that look like paths: no space, and a slash or a dot.
	paths := func(s string) map[string]bool {
		out := map[string]bool{}
		fields := strings.Split(s, "`")
		for i := 1; i < len(fields); i += 2 {
			if f := fields[i]; !strings.Contains(f, " ") && strings.ContainsAny(f, "/.") {
				out[f] = true
			}
		}
		return out
	}

	re := between("scripts/gate-files.sh", read("scripts/gate-files.sh"), "readonly gate='^(", ")'\n")
	want := map[string]bool{}
	for _, alt := range strings.Split(re, "|") {
		want[strings.TrimSuffix(strings.ReplaceAll(alt, `\.`, "."), "$")] = true
	}
	// The list as #607 leaves it, written out by hand so a dropped alternative fails here too.
	for _, p := range []string{".agents/review-policy.json", "scripts/merge-check.sh", "scripts/gate-files.sh", ".github/workflows/", ".gitea/workflows/", "internal/review/", ".agents/hosts/", "Taskfile.yml", "cmd/ateam/review.go"} {
		if !want[p] {
			t.Errorf("scripts/gate-files.sh: gate list lacks %s", p)
		}
	}

	spec := read("openspec/specs/harness/spec.md")
	if !strings.Contains(spec, "### Requirement: One gate-file list") {
		// Until the change is archived the Requirement lives in its delta.
		matches, err := filepath.Glob(filepath.Join(root, "openspec", "changes", "*", "specs", "harness", "spec.md"))
		if err != nil {
			t.Fatal(err)
		}
		spec = ""
		for _, m := range matches {
			if b, err := os.ReadFile(m); err == nil && strings.Contains(string(b), "### Requirement: One gate-file list") {
				spec = string(b)
			}
		}
	}
	row := "| `gate-files+review` | A PR touching a gate file ("
	copies := map[string]string{
		"AGENTS.md":                  between("AGENTS.md", read("AGENTS.md"), row, ")"),
		".agents/rules-index.md":     between(".agents/rules-index.md", read(".agents/rules-index.md"), row, ")"),
		".agents/protocol.md § 4":    between(".agents/protocol.md", read(".agents/protocol.md"), "**Gate files (#140).**", "`scripts/gate-files.sh` holds the one machine-read list"),
		"harness One gate-file list": between("harness spec", spec, "### Requirement: One gate-file list", ". `AGENTS.md`"),
	}
	for name, text := range copies {
		got := paths(text)
		for p := range want {
			if !got[p] {
				t.Errorf("%s does not name gate file %s", name, p)
			}
		}
		for p := range got {
			if !want[p] {
				t.Errorf("%s names %s, which scripts/gate-files.sh does not gate", name, p)
			}
		}
	}
}
