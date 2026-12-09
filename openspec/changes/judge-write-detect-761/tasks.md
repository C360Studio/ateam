# Tasks: judge-write-detect-761

## 1. Approval

- [x] 1.1 Owner approves the proposal. Judged by judge-761-1796849146, codex (gpt-6-astra, medium), at sha256:9d3185219ac7 (PR #770 comment 7565329648).

## 2. Implementation

- [x] 2.1 `.agents/contracts/coordinator.md`: per the decisions, one sentence that a judge's write outside the edits `.agents/contracts/judge.md` permits for its question voids the ruling, which a fresh judge redoes (premise: judge.md permits only the proposal `Judged-by:` line and hold removal, the milestone `Order:` / issue milestone, an `After:` line, and the asked-about status label).
- [x] 2.2 `.agents/skills/coordinate/SKILL.md` *Hold-my-beer Mode*: record before the judge starts and compare before acting on its ruling (worktree `HEAD` and `git status --porcelain`; milestone description, issue milestone and labels); on a stray write, restore nothing, report to the developer run and the owner, start a fresh judge once the worktree is clean at its head. Per the ruling, the comparison checks content (`git diff HEAD`), not only `HEAD` and porcelain. Cite #751 (comment 2026-12-08) and PR #753 (comment 7557624576, commit 28a2d38) as worked examples of permitted writes.
- [x] 2.3 `.agents/contracts/developer.md`: the judge-edits paragraph also covers uncommitted edits found without the coordinator's message: commit nothing, hand off `blocked` naming them.
- [x] 2.4 Update any embedded-copy or contract-text test in `internal/bootstrap` the edits break; `task verify` and `ateam doctor --check` green; evidence recorded here.
  Evidence at 9b9342f: `task verify` exit 0 on a clean tree; `./bin/ateam doctor --check` exit 0, `violations: []` (warnings: the installed hook binary is main's build, shared forge token). Pins added to `TestInitShipsJudgeContract` (`internal/bootstrap/coordinator_test.go`). Mutation (cp + SHA-256): replacing "voids that ruling" in `coordinator.md` made the test fail with `lacks "A judge's write outside ..."` (detection); restored SHA matched and the test passed.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
