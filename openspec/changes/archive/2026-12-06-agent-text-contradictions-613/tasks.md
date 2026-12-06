# Tasks: agent-text-contradictions-613

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:8b8a300aa452, recommended D1–D3, quick track confirmed (https://github.com/C360Studio/ateam/pull/658#issuecomment-7460679264).

## 2. Implementation

- [x] 2.1 D1: `AGENTS.md:83` and its `.agents/rules-index.md` row, `.agents/protocol.md:30`, `.agents/skills/design/SKILL.md:30` ("one owner edit"), and the `templates.go` rows at `:225`/`:265` and protocol copy; name `Judged-by:` in protocol § 2 step 1. Accept: no sentence says only the owner writes `Approved-by:` while `developer.md:9` and `coordinate/SKILL.md:28` allow a relayed approval.
- [x] 2.2 Judge: `.agents/contracts/judge.md:5` and `templates.go` judge copy name the `Judged-by:` line and hold removal as allowed edits. Accept: line 5 no longer forbids what line 7 requires.
- [x] 2.3 D2: `.agents/protocol.md:46` (`review_launch: agent` sentence) and `developer.md:5`. Accept: a coordinated developer is told not to run `ateam review request`.
- [x] 2.4 `.agents/protocol.md:95` "until the owner adds the label" reworded to the label-and-comment condition. Accept: one actor per step in that paragraph.
- [x] 2.5 Clean `main` merge defined as a merge of `main` touching none of the pull request's code files, as `internal/review/gate.go:943-962` classifies them, in `.agents/protocol.md:89`, `.agents/contracts/reviewer.md:30`, `.agents/contracts/developer.md:17` ("one of your pull request's files" becomes "one of your pull request's code files") and their shipped copies. Accept: the three state one rule, and a `main` merge touching only a shared document needs no new record in any of them.
- [x] 2.6 D3: developer contract and `coordinate/SKILL.md` (and copy) state the handoff goal opens with the reason word. Accept: a coordinator reading a handoff after a refused wake-up finds the reason in it.
- [x] 2.7 Wording tests updated where they pin a changed sentence; byte totals recorded against the baseline; `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.
  Evidence at `2e2292a`: `task verify` exit 0; `ateam doctor --check` exit 0. Pins updated in `internal/bootstrap/coordinator_test.go` (`TestInitShipsOwnerMessageRoutes`, `TestInitShipsCoordinatorMergePlan`, `TestInitShipsHerdrCoordinatorLaunches`) and `review_test.go` (`TestGeneratedContractsCarryInvariantScope`); each failed on the old shipped text before the update, which is their detection. Bytes: instruction set 126387 → 126104; `templates.go` + `review.go` 132529 → 132417. To keep the net from growing, older duplicates were cut: protocol § 2 Gate 3's later-commit clause (now points to reviewer § Record), protocol § 4's gate-files commands (the developer contract holds them), coordinate's second owner-answer sync sentence (now refers to step 2) and its repeated approval-relay clause, and the developer contract's two host-refusal sentences merged into one and its restated `Approved-by:` format. Mutation check and generated checks: not applicable (instruction text and string pins only, no new branch or parser).

## 3. Close

- [x] 3.1 After the approving review record (codex (gpt-6-astra, medium), Verdict: APPROVE at `80d93f8`, https://github.com/C360Studio/ateam/pull/658#issuecomment-7461268585): archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
