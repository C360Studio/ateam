# Tasks: compare-main-policy-509

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Policy reader (D1, D3). Premise: `cmd/ateam/review.go:107`; `defaultBranchRefs` `internal/state/wholereview.go:121-133`; prior art `internal/review/repository.go:35`. Accept: in a temp repo whose `main` ranks `codex:gpt-6.2-astra` and whose branch checkout does not, `compare --implementer claude:opus:high --reviewer codex:gpt-6.2-astra:high` exits 0; with `refs/remotes/origin/main` and a local `main` that differ, the origin copy rules; no default ref reads the checkout; `main` without the file prints `skipped: no policy`; `task mutate:check` detection on the ref order and the fallback.
- [ ] 2.2 Output (D2). Premise: `cmd/ateam/review.go:124-134`. Accept: the `compare: policy:` line names the ref and its 12-hex commit, or `working tree`; the note prints only when both files exist and differ; `task mutate:check` detection on the difference branch.
- [ ] 2.3 `review request` (D4). Premise: `cmd/ateam/reviewlaunch.go:177-190`. Accept: a branch checkout with a stale policy lists a reviewer that `main`'s policy ranks as eligible; `task mutate:check` detection.
- [ ] 2.4 Judge contract (D5): `.agents/contracts/judge.md:3` and `internal/bootstrap/templates.go:380`; `ateam doctor --check` parity green.
- [ ] 2.5 `docs/model-review.md` line and spec delta; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
