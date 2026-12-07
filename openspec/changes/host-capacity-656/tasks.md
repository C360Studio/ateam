# Tasks: host-capacity-656

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design (D1 skill-text check, D2 sessions and disk only, D3 machine defaults with per-machine overrides, D4 hold and name, D5 close finished helpers). Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Capacity check paragraph in `.agents/skills/coordinate/SKILL.md` § 2 (premise: `SKILL.md:18` launches with no host check), referenced before the reviewer request (`:22`) and the judge launch (`:34`). Accept: names `getconf _NPROCESSORS_ONLN`, `df -Pk`, the three `hc ls` counts (`role=developer`, `role=judge`, `review-pr-` names), the three env overrides with their defaults, hold-and-retry, and "never stop a running session".
- [ ] 2.2 Held-launch line in § 4 owner message (premise: `SKILL.md:28` lists what the message carries). Accept: a held launch is named with its limit, adds no `owner-prompts:` count.
- [ ] 2.3 Close-out of finished judges and reviewers with `hc kill` then `hc rm` (premise: no close-out exists, design Context). Accept: never names a developer session.
- [ ] 2.4 One sentence in `.agents/contracts/coordinator.md` (premise: `coordinator.md:5`) and a paragraph in `docs/hosts.md` on the overrides. Accept: wording matches the skill.
- [ ] 2.5 Template test in `internal/bootstrap/coordinator_test.go` citing `// spec: openspec/specs/harness/spec.md#Requirement: Coordinator host capacity`. Accept: passes; `task mutate:check` on the embedded skill text records `detection` for removing the hold rule.
- [ ] 2.6 `task verify`, `ateam doctor --check` green; evidence recorded here, with `scripts/gate-files.sh` output.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
