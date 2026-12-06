# Tasks: template-source-619

## 1. Approval

- [x] 1.1 Owner approves the proposal and design: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:a67fa61700b4, D1-D3 as recommended (PR #676 ruling comment 7464275219).

## 2. Implementation

- [x] 2.1 D1: add root `templates.go` (package `ateam`) embedding the twelve paths explicitly (premise: `design.md` Context). Accept: `go build ./...` passes; deleting one listed path fails the build.
  Evidence: `templates.go` (package `ateam`) imports only `embed`. A `go build -overlay` naming `.agents/contracts/missing.md` instead of `judge.md` fails with `pattern .agents/contracts/missing.md: no matching files found`.
- [x] 2.2 D1, D2: replace the constants at `templates.go:366,376,390`, `review.go:17,44`, `canonicalSkillBodies` entries for the six skills and `t3CardHTML` `:819` with reads of the embedded files. Derive the AIP reviewer contract by trimming `reviewerRecordPRComment` (premise: `review.go:42-74`, `reviewrecord.go:51`). Accept: init output byte-identical to base for every file under the default and `review_record: aip` policies (script diff recorded here).
  Evidence: `ateam init -dir` from a base binary (origin/main 6f6bbc3) and the head binary, into an empty directory and into one holding a `review_record: aip` policy. `diff -r` over the 95 files written shows no difference. The constants were located with `go/ast` and replaced by `embedded()` reads (`internal/bootstrap/embedded.go`).
- [x] 2.3 D3: remove only the copy-equality comparisons at `coordinator_test.go:36,90`, `next_skill_test.go:68`, `parity_test.go:125,150` and `prepare_test.go:34` for embedded paths; add `TestEmbeddedTemplatesShip` and a check that the embedded reviewer contract ends with `reviewerRecordPRComment`. Accept: each instruction assertion in those tests remains; a mutation dropping one path from `defaultTemplateFiles()` gives `detection`.
  Evidence: removed only the shipped==repo comparisons (coordinator_test −17, parity_test −19, prepare_test −8, next_skill_test −3 plus a comment reworded). Every `strings.Contains` and `requireViolation` assertion in those tests is unchanged. Added `TestEmbeddedTemplatesShip` (the embedded path list against a literal list of twelve, and init writing each embedded file) and `TestEmbeddedReviewerContractEndsWithRecordSection`. Mutations (`task mutate:check` overlays), each `detection`:
  - dropping `.agents/contracts/judge.md` from `defaultTemplateFiles()` fails with "init did not write .agents/contracts/judge.md";
  - not trimming the PR-comment record from `reviewerContractBody` fails with "still holds the PR-comment record section".
- [x] 2.4 `task verify` and `ateam doctor --check` green; Go bytes and removed test lines recorded. Gate files: this change will touch none.
  Evidence at `91d97e1`: `task verify` exit 0 on a clean tree (`revive` included); `ateam doctor --check` (`go run ./cmd/ateam`) exit 0.
  Bytes:
  - `internal/bootstrap/templates.go` 114,580 -> 56,216;
  - `review.go` 26,801 -> 10,819;
  - new `embedded.go` 1,366 and root `templates.go` 934;
  - Go source total 141,381 -> 69,335.

  Test lines: −47 copy-equality lines, +78 for the two new tests. Generated checks: not used. The input is a fixed list of twelve files, covered by the literal path list and a byte-for-byte init diff under both record policies.
- [x] 2.5 Merge `main` after #670 (cleanup skill). Accept: init output stays byte-identical, and `cleanup` joins the embed if its shipped copy equals the repository file (`design.md` Risks).
  Evidence at `33c9ebe`: `cleanup` shipped byte-identical to `.agents/skills/cleanup/SKILL.md` at `origin/main` a626311 (the base binary's init output compared with the repository file), so it is embedded, making 13 files. `cleanup_test.go`'s shipped==repo comparison was removed (−8 lines) and its instruction assertions kept. `ateam init` from a base binary built at `origin/main` and from the head binary: `diff -r` over 101 files, default and `review_record: aip` policies, shows no difference. `task verify` exit 0; `ateam doctor --check` exit 0. Go source vs the new base: 146,590 -> 69,796 bytes.

## 3. Close

- [x] 3.1 After the approving review record (codex APPROVE at `45c4309`, https://github.com/C360Studio/ateam/pull/676#issuecomment-7464660919): archive this change in a document-only commit (stage the tick), hand off `holding`, and arm auto-merge when the coordinator says so.
