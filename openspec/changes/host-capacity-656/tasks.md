# Tasks: host-capacity-656

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design (D1 skill-text check, D2 sessions and disk with helper-first admission, D3 machine defaults with validated per-machine overrides, D4 hold, name and capacity deadlock, D5 close finished helpers and developers after their closed handoff, keep a reviewer awaiting fixes). Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [x] 2.1 Capacity check paragraph in `.agents/skills/coordinate/SKILL.md` § 2 (premise: `SKILL.md:18` launches with no host check), referenced before the reviewer request (`:22`) and the judge launch (`:34`). Accept: names `getconf _NPROCESSORS_ONLN`, `df -Pk`, one `hc ls --json` snapshot filtered by `parent` with the three counts (`role=developer`, `role=judge`, `review-pr-` names), the admission order (close finished helpers, held helpers first, a developer only with a slot left for a helper, reviewer cap), the three env overrides with positive-integer validation and fallback, the floor named a heuristic, hold-and-retry, and "never stop a running session".
- [x] 2.2 Held-launch line in § 4 owner message (premise: `SKILL.md:28` lists what the message carries). Accept: a held launch is named with its limit; a capacity deadlock (every live session a developer waiting, or a cap below 2) is named with its clearing actions and not retried until the owner answers or a session ends; neither adds an `owner-prompts:` count.
- [x] 2.3 Close-out of finished judges and reviewers with `hc kill` then `hc rm` (premise: no close-out exists, design Context). Accept: closes a judge after its ruling, a reviewer only after an approving record, a closed PR or a declined round; keeps a `REQUEST CHANGES` reviewer for the `--reviewer-session` round; never names a developer session.
- [x] 2.4 One sentence in `.agents/contracts/coordinator.md` (premise: `coordinator.md:5`) and a paragraph in `docs/hosts.md` on the overrides. Accept: wording matches the skill.
- [x] 2.5 Template test in `internal/bootstrap/coordinator_test.go` citing `// spec: openspec/specs/harness/spec.md#Requirement: Coordinator host capacity`. Accept: passes; `task mutate:check` on the embedded skill text records `detection` for removing the hold rule, the reserved helper slot and the keep-reviewer-awaiting-fixes rule; the test cites each scenario's phrases (all-developers-waiting deadlock, `REQUEST CHANGES` -> fixes -> same-session re-review).
  Evidence: test `TestInitShipsHostCapacityCheck` (`internal/bootstrap/coordinator_test.go`); `TestInitShipsReviewOnGreenChecks` phrase updated for the § 3 edit. SKILL.md is embedded with `go:embed`, so mutation used the protocol's non-Go method (`cp` backup, SHA-256 d6953061… before and after, matching): M1 hold rule replaced by "dropped" → `detection`; M2 reserved helper slot removed → `detection`; M3 REQUEST CHANGES reviewer closed after any record → `detection`; each failed at the expected `lacks` assertion and the restored file passes. M4 (owner's D5 change, 2026-12-07) developer-close rule loosened to "once its `status` is `done`" → `detection` (SHA-256 74daa509… restored). Generated checks: not applicable, shipped instruction text only (no parser, loop or state logic in Go).
- [x] 2.6 `task verify`, `ateam doctor --check` green; evidence recorded here, with `scripts/gate-files.sh` output.
  Evidence at 098f372: `task verify` exit 0 on a clean tree (after `npm ci` in `ui/`); `ateam doctor --check` exit 0 with a binary built from this tree (warnings only: hook latency 16.6 ms over the 10 ms target, stale MCP processes, an unranked codex model in the user's `~/.codex/config.toml`). Gate files: none in the plan; `scripts/gate-files.sh` output is in the ready handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
