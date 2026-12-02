# Tasks: dogfood-friction-547

## 1. Approval

- [x] 1.1 Owner (or a judge under hold-my-beer) approves the proposal and design.

## 2. Implementation

- [x] 2.1 D3 `internal/hook/hook.go:122-126,170-172`: skip `WriteWriterLease` on session-start, before-prompt and turn-end when `st.IsDefaultBranch(br)` (`internal/state/settings.go:176`). Accept: hook tests that a session on `main` (fallback) and on a configured `default_branch` writes no `.ateam/writer.json`, that a feature branch and a detached checkout still do, and that an existing lease in a default-branch checkout is left byte-for-byte unchanged; `task mutate:check` `detection` with the condition removed.
- [x] 2.2 D5 `internal/state/openspec.go:222,249,332-335`: remove `holdWordRe` and its case, so only `holdMarker` (`:362-374`) yields the caveat the spec delta names. Accept: `ClassifyTaskLine` rows for the three prose words from the spec scenario (no caveat) and the second spec scenario's task (one caveat); `openspec_test.go:30-35` fixture unchanged and passing; `task mutate:check` `detection` with the case restored.
- [x] 2.3 D4 `internal/testspec/check.go:139-149`: when node fails with `Cannot find module 'typescript'`, fail naming `npm ci` in `ui/` and `task ui:install`. Implemented on node's own error rather than a stat of `ui/node_modules/typescript`: `vitest.mjs:13` resolves `typescript` with `createRequire` from `ui/package.json`, which also finds a copy hoisted into a parent `node_modules`, so a stat would fail a layout that works today. Accept: `TestVitestIntegration`'s missing-installation case asserts the message.
- [x] 2.4 D1, D6 `.agents/skills/handoff/SKILL.md:22`, `.agents/contracts/developer.md:11`, `.agents/skills/coordinate/SKILL.md:22` and their copies in `internal/bootstrap/templates.go` / `review.go`: correction posts a new comment that supersedes; `--no-post` is not a correction; `gh pr checks` exit 8 means pending. Accept: shipped-text assertions in `internal/bootstrap`; `ateam doctor --check` parity.
- [x] 2.5 D2 `.agents/protocol.md:32-33`, `.agents/skills/coordinate/SKILL.md:10`, `.agents/skills/pickup/SKILL.md:27` and templates: the `--no-track` claim command and `push -u`. Accept: shipped-text assertion; `ateam doctor --check` parity.
- [x] 2.6 Spec delta: two ADDED Requirements in `specs/harness/spec.md` (D3, D5); `task spec:check`, `task test:spec`.
- [x] 2.7 File item 8 as its own issue (Open Question 1, decided) with the post-push reproduction and the requirement that a stale file list cannot report success for the revision being judged (a printed head SHA alone is not the fix); link it on #547 and PR #590 before #547 closes.
- [x] 2.8 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output and its commit in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
