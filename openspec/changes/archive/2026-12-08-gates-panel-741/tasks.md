# Tasks: gates-panel-741

## 1. Approval

- [x] 1.1 Owner approves `proposal.md` and `design.md`. Done: judge approval at sha256:6c3319de411b under hold-my-beer (PR #750 comment 7534363540).

## 2. Server

- [x] 2.1 Add `GateFiles []string` and `GateFilesUnknown bool` to `WorktreeSession` per D3: for the open PR card on the worktree's branch, the paths changed at the card's `HeadSHA` against its merge base with `origin/<default>`, both old and new rename paths (`git diff --name-status -M`), matched against the pattern read from `scripts/gate-files.sh`'s `readonly gate=` line; a missing head object or base, missing script or pattern, or failed read sets `GateFilesUnknown` (premises `internal/state/sessions.go:11-24`, `internal/state/commitstatus.go:268-293`, `scripts/gate-files.sh:30`, `:131`). Accept: Go test over a temp repo asserting literals for a branch changing `Taskfile.yml`, one changing only docs, a rename out of a gate path (`Taskfile.yml` to `docs/x.yml`), a worktree whose local head adds a gate-file commit the card's `HeadSHA` lacks (no gate files), a card head missing locally and a repo without the script (both unknown).
- [x] 2.2 Add `GateApprovedSHA` to `BoardCard` in `setPRComments` with `gate-files.sh`'s recognition: a comment body that, after leading whitespace, begins `gate-change-approved: ` and 7–40 hex characters not followed by a letter or digit, lowercased, newest match winning; kept on an unread sync like the review fields (premises `internal/state/forge.go:229-238`, `internal/state/state.go:606-612`, `scripts/gate-files.sh:152`). Accept: Go test with an older and a newer approval, an abbreviated and an uppercase sha, an approval on a later line of an ordinary comment (not recognized), and a newer approval for an older sha revoking an earlier one at the head.
- [x] 2.3 Add `Rulings []Ruling` to `BoardCard` per D5 from PR comments and open issues' comments, keeping comment `url` and `createdAt` (premises `forge.go:300`, `forge.go:640-683`, `forge.go:719-754`; Gitea paths `forge.go:380-425`). Accept: Go test over GitHub and Gitea payloads with a ruling, a `Ruling:` line without `Question:`, and a fenced one.
- [x] 2.4 Add the shape sentence to `.agents/contracts/judge.md` (premise `judge.md:7`). Accept: `ateam doctor --check` green.

## 3. Board

- [x] 3.1 `ownerGates` and `recentRulings` in `ui/src/lib/board.ts` per D1, D3, D4 (premises `board.ts:133-149`, `cmd/ateam/reviewlaunch.go:404`). Accept: Vitest fixture with one of each gate kind, a gate-file PR approved at an older head, one approved with an abbreviated prefix of the live head and the label (cleared), the same without the label (listed), one with gate files unknown (shown as not checked), a PR at two and at three rejections with and without a continue line, asserting rows against literals.
- [x] 3.2 `GatesPanel.svelte` between Current Ops and the tabs per D2, loading `/api/openspec` beside `/api/state`; agent text only in a labelled agent-written box; no button or form (premises `ui/src/routes/+page.svelte:382-389`, `+page.svelte:459-577`). Accept: Vitest render test for rows, the empty state, the gate-files-not-checked note and that the panel holds no button; `task ui:check` green.
- [x] 3.3 Playwright journey in `ui/e2e/board.spec.ts`: the built board shows the panel with a fixture gate and ruling and no write control. Accept: `task ui:e2e` green.
- [x] 3.4 Spec delta: the new Requirement in `specs/harness/spec.md`; every new test cites it. Accept: `task test:spec` and `task spec:check` green.
- [x] 3.5 Mutation evidence (protocol § 3): drop the head-prefix comparison in 3.1, drop the rename old path in 2.1, accept a later-line approval in 2.2, and the `Question:` check in 2.3 (`task mutate:check`, `cp` + SHA-256 for TS). Accept: each reported as `detection`/`survivor`/`invalid`/`inconclusive`. Done: four `detection`s (rename old path skipped; later-line approval accepted; `Question:` check dropped; exact head match in place of prefix); records in PR #750.

## 4. Close

- [x] 4.1 `task verify`, `task ui:e2e` and `ateam doctor --check` green. Done at the implementation commit.
- [x] 4.2 After the approving review record, archive this change in a document-only commit and hand off `holding`. Archived after the approving record (codex (gpt-6-astra, medium), APPROVE at e2006a5); the coordinator released the PR to arm directly.
