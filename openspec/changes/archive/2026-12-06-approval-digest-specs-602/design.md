# Design: approval-digest-specs-602

Drafted by claude (opus, medium), following the read-only design skill, from #602 and its triage comment. Line numbers are at `4816b3a`.

## Context

- `internal/state/approval.go:69-85` `ApprovalDigest(proposal, design)`: sha256 over `proposal.md` without `Approved-by:` and `Judged-by:`, then `design.md` when non-nil, each LF-normalized and length-prefixed (`proposal.md %d\n`, `design.md %d\n`). Introduced by `acec56d` (#272).
- `approval.go:103-125` `approvalOf` classifies `unapproved`/`approved`/`stale`/`unbound`/`judged` against that digest; `Judged-by:` binds to the same digest (#424), so it follows this change with no extra code.
- `approval.go:135-165` `staleSource` names the changed file: `git status --porcelain` then `git log -1 --name-only` over `proposal.md` and `design.md` only (`:136`).
- `approval.go:204` `ApproveEdits` writes the bound line with `ApprovalDigest(proposal, design)`.
- Callers: `internal/state/openspec.go:456-475` (local scan for `spec-queue`/`spec-check`, reads from disk, calls `staleSource` on stale); `internal/state/commitstatus.go:288-302` (`ateam/proposal` status, reads each file with `git show <head>:<path>`); `internal/web/server.go:836-871` (board approve: reads the three files through `ForgeFiles.Read` at one head, compares digests at `:855`, passes `design.md` as `unchanged` at `:870`).
- `internal/state/forgefiles.go:34-45` `ForgeFiles` has `Head`, `Read`, `Write`, `Login`, no directory listing. `:162` GitHub and `:328` Gitea read `contents/<path>?ref=`; both forges answer that endpoint with a JSON array when the path is a directory. `:342-365` Gitea's `Write` re-sends each `unchanged` file so a moved blob refuses the commit; GitHub's refuses on a moved branch head.
- Spec: `openspec/specs/harness/spec.md:110` and `:115-117` (digest of `proposal.md` and `design.md`; archive leaves it unchanged), `:1111` (status), `:1335`/`:1349` (board), `:1573` (judge binds to the same digest).
- Text naming the two files: `.agents/protocol.md:30`, `internal/bootstrap/templates.go:294` (its copy), `AGENTS.md:84` (rule row), `docs/adoption.md:24` and `:190`, `docs/daily-use.md:39`.
- Tests: `internal/state/approval_test.go:14` `TestApprovalDigest`, `:76` `TestCheckOpenSpecApprovalStates`, `:181` `TestApproveEdits`, `:313` `TestApprovalDigestIgnoresBothLines`; board approve tests in `internal/web`.

## Goals / Non-Goals

**Goals:** an approval binds to every normative file of the change, so any edit to a spec delta after approval is caught by `spec-check`, the status and the board, on GitHub and Gitea.

**Non-goals:** `tasks.md` (D2); #623; files under `specs/` outside OpenSpec's `<capability>/spec.md` layout.

## Decisions

**D1. Which spec files the digest covers.**
- **(a) Recommended: `specs/<capability>/spec.md`, one level, sorted by path, appended only when at least one exists.** Each is hashed as `specs/<cap>/spec.md %d\n<content>`, LF-normalized like the others. It is OpenSpec's only delta layout (`openspec validate` reads nothing else), so it covers every normative line. A change with no deltas hashes exactly the bytes it does today: its digest does not move. Cost: ~15 lines in `approval.go`; signature becomes `ApprovalDigest(proposal, design []byte, specs map[string][]byte)`. Blast radius: four callers. Forecloses nothing: a deeper layout can be added if OpenSpec gains one.
- **(b) Every file under `specs/**`** (the issue's wording). Also covers notes or stray files no tool reads; the board needs a recursive tree read. More reads, no more normative coverage.
- **(c) The whole change directory except `tasks.md`.** Same as (b) plus files nobody approves.
- *Adopter seam:* none to configure. A developer who edits a spec delta after approval now sees `spec-check` fail naming that file, and must ask for the owner's line again.

**D2. `tasks.md`.**
- **(a) Recommended: left out, and the Requirement says why.** Every lifecycle step edits it after approval: removing the hold (the approving edit itself), ticking tasks, appending a `REQUEST CHANGES` round's tasks (protocol § 2 step 5), ticking all at archive. Its premises and acceptance checks are reviewed by the code reviewer.
- **(b) Cover it with checkboxes and the hold line masked.** Appended review tasks would still stale the approval; the masking is a new parser. Cost and churn without a caller asking for it.
- *Adopter seam:* none.

**D3. The board approve path.**
- **(a) Recommended: list the change's `specs/` through the forge and read each `spec.md` at the same head.** Add `List(ctx, ref, dir) ([]string, error)` to `ForgeFiles`, using the contents endpoint both forges already serve (array answer; 404 = none). Spec files join `unchanged`, so Gitea refuses a commit when one moved, GitHub via the head. Cost: one method per forge plus fakes, ~40 lines. Blast radius: the approve handler only.
- **(b) Refuse changes with spec deltas with 400 "approve in your editor".** ~5 lines, but the board loses approval for most design-track changes.
- *Adopter seam:* none; the endpoint and request are unchanged.

**D4. Upgrade.**
- **(a) Recommended: no compatibility path.** On upgrade an in-flight change with spec deltas and a filled `Approved-by:` or `Judged-by:` reports `stale`; the owner re-approves at the printed digest. The release note names this. ateam itself has no in-flight change today.
- **(b) Also accept the old two-file digest.** Leaves the gap open on exactly the changes it affects, indefinitely.
- *Adopter seam:* an adopting repository mid-milestone sees `spec-check` fail on approved changes after upgrading; doing nothing blocks `task verify` until re-approval.

## Risks / Trade-offs

- `staleSource` gains the `specs` directory as a pathspec so an added or deleted delta is named (`git status`/`git log` report deletions); the name it prints for a deleted file is the path git gives.
- Archive: the `openspec archive` CLI applies deltas to `openspec/specs/` and moves the change; whether it rewrites the moved delta files is untested here. Archived changes are never checked by `spec-check`, and the commit status is informational, so a rewrite would at worst show `approval stale` on an archive commit's status. Checked by a task.
- Gitea: a spec delta added between the board's read and its write lands unguarded, the same limit the existing `shortcut:` at `forgefiles.go:362` names for `design.md`; `spec-check` then fails on the stale digest.

## Migration Plan

Release note line: "The approval digest now covers a change's `specs/*/spec.md`; approvals on in-flight changes with spec deltas turn stale and need the owner's line again at the digest `spec-queue` prints."

This change carries a spec delta, so the approval given at today's two-file digest turns stale at task 2.1's commit; task 2.7 asks the owner for the line again at the digest `spec-queue` then prints, before ready-for-review.

## Open Questions

- **OQ1 (owner ruling): D1 file set?** Recommended (a).
- **OQ2 (owner ruling): D2 leave `tasks.md` out?** Recommended (a).
- **OQ3 (owner ruling): D3 board lists spec files or refuses such changes?** Recommended (a).
- **OQ4 (owner ruling): D4 no compatibility path?** Recommended (a).
