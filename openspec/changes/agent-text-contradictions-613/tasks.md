# Tasks: agent-text-contradictions-613

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: `AGENTS.md:83` and its `.agents/rules-index.md` row, `.agents/protocol.md:30`, `.agents/skills/design/SKILL.md:30` ("one owner edit"), and the `templates.go` rows at `:225`/`:265` and protocol copy; name `Judged-by:` in protocol § 2 step 1. Accept: no sentence says only the owner writes `Approved-by:` while `developer.md:9` and `coordinate/SKILL.md:28` allow a relayed approval.
- [ ] 2.2 Judge: `.agents/contracts/judge.md:5` and `templates.go` judge copy name the `Judged-by:` line and hold removal as allowed edits. Accept: line 5 no longer forbids what line 7 requires.
- [ ] 2.3 D2: `.agents/protocol.md:46` (`review_launch: agent` sentence) and `developer.md:5`. Accept: a coordinated developer is told not to run `ateam review request`.
- [ ] 2.4 `.agents/protocol.md:95` "until the owner adds the label" reworded to the label-and-comment condition. Accept: one actor per step in that paragraph.
- [ ] 2.5 Clean `main` merge defined as a merge of `main` touching none of the pull request's code files, as `internal/review/gate.go:943-962` classifies them, in `.agents/protocol.md:89`, `.agents/contracts/reviewer.md:30`, `.agents/contracts/developer.md:17` ("one of your pull request's files" becomes "one of your pull request's code files") and their shipped copies. Accept: the three state one rule, and a `main` merge touching only a shared document needs no new record in any of them.
- [ ] 2.6 D3: developer contract and `coordinate/SKILL.md` (and copy) state the handoff goal opens with the reason word. Accept: a coordinator reading a handoff after a refused wake-up finds the reason in it.
- [ ] 2.7 Wording tests updated where they pin a changed sentence; byte totals recorded against the baseline; `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
