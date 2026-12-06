# Tasks: fix-or-disclose-657

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Ladder step 1: `AGENTS.md:17` (one short clause), `.agents/skills/ponytail/SKILL.md:23`, `internal/bootstrap/templates.go:185` and `:547`. Accept: step 1 says it cuts mechanism, not an input users already have, and that declaring one unsupported goes to the owner as `OPEN-Q` with the fix's cost.
- [ ] 2.2 Judge: `.agents/contracts/judge.md` simplicity paragraph and the `templates.go` judge copy. Accept: on fix or document, a reachable input gets the simplest fix or "cannot decide", never a ruling out on simplicity; the #532 sentence for surplus mechanism stays.
- [ ] 2.3 Developer and reviewer: `.agents/contracts/developer.md`, `.agents/contracts/reviewer.md` and their `internal/bootstrap/review.go` copies. Accept: a disclosure of a reachable input without an owner decision on record is a contract violation the reviewer names; the developer may recommend it with who hits the case and the fix's cost.
- [ ] 2.4 Coordinator: `.agents/contracts/coordinator.md` owner-gate and hold-my-beer paragraphs and the `templates.go` copy (plus `.agents/skills/coordinate/SKILL.md` only if it lists judge gates the contract changes). Accept: fix-or-disclose is asked of the owner before any judge, with who hits it, the fix and its schedule cost; a disclosure carries an open issue placed in a milestone.
- [ ] 2.5 Wording tests updated where they pin a changed sentence; `AGENTS.md` byte count recorded; `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
