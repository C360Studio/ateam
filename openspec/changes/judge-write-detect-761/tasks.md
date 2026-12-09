# Tasks: judge-write-detect-761

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `.agents/contracts/coordinator.md`: per the decisions, one sentence that a judge's write outside the edits `.agents/contracts/judge.md` permits for its question voids the ruling, which a fresh judge redoes (premise: judge.md permits only the proposal `Judged-by:` line and hold removal, the milestone `Order:` / issue milestone, an `After:` line, and the asked-about status label).
- [ ] 2.2 `.agents/skills/coordinate/SKILL.md` *Hold-my-beer Mode*: record before the judge starts and compare before acting on its ruling (worktree `HEAD` and `git status --porcelain`; milestone description, issue milestone and labels); on a stray write, restore nothing, report to the developer run and the owner, start a fresh judge once the worktree is clean at its head. Cite #751 (comment 2026-12-08) and PR #753 (comment 7557624576, commit 28a2d38) as worked examples of permitted writes.
- [ ] 2.3 `.agents/contracts/developer.md`: the judge-edits paragraph also covers uncommitted edits found without the coordinator's message: commit nothing, hand off `blocked` naming them.
- [ ] 2.4 Update any embedded-copy or contract-text test in `internal/bootstrap` the edits break; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
