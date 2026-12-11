# Tasks: skill-wording-781

## 1. Approval

- [x] 1.1 Proposal approved by the judge.

## 2. Implementation

- [x] 2.1 Per decision 1, reword the nine canonical skills (premise: `.agents/skills/*/SKILL.md`, 366 lines at `302cba7`). Accept: Check exact commands, identifiers, fields, error messages and quoted decisions wherever they occur, and preserve distinctions between permission, obligation and uncertainty.
- [x] 2.2 Reword the ponytail and preflight adopter templates (premise: `internal/bootstrap/templates.go` `canonicalSkillBodies`) and the aip review-pr body (premise: `internal/bootstrap/reviewrecord.go` `reviewPRSkillAIP`) to match 2.1. Accept: Check exact commands, identifiers, fields, error messages and quoted decisions wherever they occur, and preserve distinctions between permission, obligation and uncertainty. `go test ./internal/bootstrap/...` green.
- [x] 2.3 Update any test that asserts a changed sentence to the new literal, retaining its behavioural coverage. Accept: `task test:unit` green.
- [x] 2.4 Done by the reviewer in PR #794 comments 7633854439 (round 1) and 7634122367 (round 2, APPROVE at a814ecb). Per decision 2, the independent reviewer compares the old and new instructions for each skill in the diff and records whether the same evidence leads to the same actor, action and stop condition, including approval, posting, verdicts and worktree removal where applicable.
- [x] 2.5 Per decision 3, run `ateam init` in two disposable directories (plain and `review_record: aip`) and record that the skill bodies match, adapters resolve and `ateam doctor --check` passes; confirm required records still parse using the existing checks (the review-record and handoff parsing tests in `task test:unit`, and `ateam state spec-check`). `task verify` green.

## 3. Review round 1 (PR #794 comment 7633854439, REQUEST CHANGES at a1bc1ee)

- [x] 3.1 Keep the MCP tool and the CLI under one preference in pickup step 1, with the separate `dir` sentence (premise: `.agents/skills/pickup/SKILL.md:14` read "Prefer calling ...; otherwise run ..." at a1bc1ee; base "Prefer calling ... or running ..."). Accept: `TestAdopterWordingInGeneratedAndRepoFiles` pins the pickup and handoff either-interface sentences in the generated and repository copies; restoring the a1bc1ee pickup file gives `detection` (cp + SHA-256, checksum unchanged after restore).

## 4. Close

- [x] 4.1 Done: baseline recorded on #781 (comment 7633657612); approving record codex (gpt-6.2-astra, medium), APPROVE at a814ecb (PR #794 comment 7634122367). Before the archive commit, record on #781 the baseline pin `v0.6.3` (`302cba7`) and its skill-file revisions. After the approving review record, archive this change in a document-only commit. The candidate pin (the v0.6.4 tag when it exists, else this pull request's merge commit) and its skill-file revisions are recorded on #781 after merge, outside this task list: neither exists at the archive step, and the archive commit must tick every task.
