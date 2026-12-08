# Tasks: judge-gate-proposals-702

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
    Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Policy field (premise: `internal/review/policy.go:42-45` has `HoldMyBeer` and no gate-proposal field; gate file). Accept: `JudgeGateProposals bool \`json:"judge_gate_proposals,omitempty"\``; `internal/review/policy_test.go` (gate file) covers true, false, absent and a string, citing the new scenario; mutation dropping the JSON tag shows `detection`.
- [ ] 2.2 Judge contract (premise: `.agents/contracts/judge.md:7` answers "cannot decide" on any gate-file `tasks.md`). Accept: the sentence adds "unless the default branch's `.agents/review-policy.json` sets `"judge_gate_proposals": true`", read as compare reads it, and says `gate-change-approved` stays the owner's.
- [ ] 2.3 Coordinator contract (premise: `.agents/contracts/coordinator.md:9` starts no judge for a gate-file proposal). Accept: it starts one while the default branch's policy sets `judge_gate_proposals`; the unit still stops for the owner's `gate-change-approved` at its live head.
- [ ] 2.4 Docs (premise: `docs/model-review.md:160` keeps gate-file proposals the owner's; `docs/daily-use.md:103` introduces hold-my-beer). Accept: both name the setting, its default, its D3 source and D1 scope.
- [ ] 2.5 Literals in `internal/bootstrap/coordinator_test.go` (premise: `:107` asserts the old judge sentence) for both contracts; mutation removing the coordinator clause shows `detection`.
- [ ] 2.6 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr> <sha>` output at the pushed head in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, ask the owner's gate approval last, and arm auto-merge when the coordinator says so.
