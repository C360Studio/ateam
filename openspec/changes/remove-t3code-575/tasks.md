# Tasks: remove-t3code-575

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`, `design.md` and the spec deltas at the digest `ateam state spec-queue` prints. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 detection (`cmd/ateam/reviewlaunch.go:56-79`): drop the `T3CODE_THREAD_ID` case, its `return_to` and the T3 words in the comment. Accept: `TestDetectHost` (`reviewlaunch_test.go:61-73`) rows `T3CODE_THREAD_ID` alone → `cli`/""; with `HC_TERMINAL_ID=t2` → `herdr`/`t2`; `ATEAM_HOST` override rows kept without T3; `task mutate:check` `detection` with the case restored.
- [ ] 2.2 D1 manifest: delete `.agents/hosts/t3code.toml`; drop `t3code` from the loops at `reviewlaunch_test.go:140,800` and the fixture at `:520-524`. Accept: `go test ./cmd/ateam`.
- [ ] 2.3 D1 card: delete `.agents/skills/handoff/t3-card.html`, `internal/bootstrap/t3card_test.go`, the embed (`templates.go:20`, `internal/bootstrap/embedded.go:20`, `embedded_test.go:40`), `internal/bootstrap/templates.go:502,536-545`, and the paragraph in `.agents/skills/pickup/SKILL.md:40` and `.agents/skills/handoff/SKILL.md:42`. Accept: `ateam doctor --check` parity; `go test ./internal/bootstrap`.
- [ ] 2.4 Claim rule (`AGENTS.md:99`, `.agents/protocol.md:30`, `internal/bootstrap/templates.go:532`, `internal/bootstrap/reviewrecord.go:27`): drop "T3 Code" and the `t3/<topic>` clause. Accept: `TestInitClaimNamesHostCreatedWorktrees` (`reviewrecord_test.go:170`) asserts the new wording and no `T3`; `AGENTS.md` byte cap holds.
- [ ] 2.5 D2 (`internal/state/state.go:3658-3660`, `state_test.go:2046-2115`): reword the comment; rename `t3/...` fixture branches to `feature/...`. Accept: `go test ./internal/state` unchanged results.
- [ ] 2.6 Docs and skills: `docs/hosts.md:3,23-31,51,63,69` (remove; add the D3 removal line), `README.md:66,124`, `docs/adoption.md:78,267`, `docs/daily-use.md:100`, `.agents/skills/coordinate/SKILL.md:30`. Accept: the `git grep` in the proposal's Definition of Done.
- [ ] 2.7 Spec deltas (this change's `specs/harness/spec.md`, `specs/model-review/spec.md`); `task spec:check`.
- [ ] 2.8 `task verify`, `ateam doctor --check`; `scripts/gate-files.sh <pr> <sha>` output quoted in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`; on the coordinator's message merge `main`, ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when told.
