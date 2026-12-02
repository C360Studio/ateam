# Tasks: prepare-skill-564

## 1. Approval

- [x] 1.1 Owner (or a judge under hold-my-beer) approves the proposal and design.

## 2. Implementation

- [x] 2.1 Skill (premise `.agents/skills/coordinate/SKILL.md:14` entry conditions, `openspec/specs/harness/spec.md:1413-1453,1742-1759`, `internal/state/forge.go:942-952`): write `.agents/skills/prepare/SKILL.md` with numbered steps: read the repository and forge and report preconditions (`main` CI, the four standard labels, `.agents/hosts/` when runs will be launched); ask only what it cannot read, two to four choices with one recommended; draft one plan per D2 within the Q5 limit; on the owner's yes write it with `gh` or `tea`/API v1 and record it per D3; then `ateam state sync`, `ateam state queue-check` and `ateam state next --milestone '<title>'` per prepared milestone, and report. Adapters `.claude/skills/prepare/SKILL.md`, `.gemini/commands/prepare.toml`. Accept: `ateam doctor --check` green with `prepare` canonical. Done: `.agents/skills/prepare/SKILL.md` (steps 1–5) with both adapters; `ateam doctor --check` exits 0 with `adopter_skills: []`.
- [x] 2.2 Bootstrap (premise `internal/bootstrap/bootstrap.go:29,439-447`, `internal/bootstrap/templates.go:395,702-709`): add `prepare` to `canonicalSkills`, `requiredSkillMarkers` (`## 1.`, `ateam state queue-check`, `Owner decision`) and `canonicalSkillBodies`, kept equal to the repository file by parity. Accept: an init test into an empty directory finds the skill and both adapters; `task mutate:check` shows `detection` for dropping `prepare` from `canonicalSkills` and for dropping its marker. Done: `TestInitShipsPrepareAsCanonical` (`internal/bootstrap/prepare_test.go`); `task mutate:check` on `internal/bootstrap/bootstrap.go` gives `detection` for dropping `prepare` from `canonicalSkills` and for dropping its `requiredSkillMarkers` entry.
- [x] 2.3 Docs (premise `docs/daily-use.md:96-103`, README.md:79, `docs/adoption.md:31`, `docs/brownfield.md:41,129`, `.agents/README.md`): § 7 names `prepare` as the step before `/coordinate`; "seven" skills becomes "eight"; spec delta. Accept: `task spec:check` green. Done: `docs/daily-use.md` § 7 step 1, README.md, `docs/adoption.md`, `docs/brownfield.md` (count, list and markers), `.agents/README.md`; `task spec:check` green.
- [x] 2.4 End-to-end run per D4 on `ateam-prepare-scratch`: greenfield milestone, then a second with `After:`; quote `ateam state queue-check` (no finding naming a prepared milestone or its issues) and `ateam state next --milestone '<title>'` (names an issue) for each on the PR. Hand off naming the repository's deletion as owed by the owner. Done: https://github.com/cglusky/ateam-prepare-scratch (private); evidence at https://github.com/C360Studio/ateam/pull/594#issuecomment-7358918196: both milestones `queue: no findings`, each `next --milestone` names an issue. Deletion owed by the owner.
- [x] 2.5 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff. Done at 0adddb0: `task verify` exit 0 (includes `bench:selftest`), `ateam doctor --check` exit 0.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
