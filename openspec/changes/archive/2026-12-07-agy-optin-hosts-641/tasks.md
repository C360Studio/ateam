# Tasks: agy-optin-hosts-641

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 `.agents/skills/coordinate/SKILL.md` § 2 (premise: line 18, "Start an agy run only while your environment sets `ATEAM_AGY_UNATTENDED=1`"): name the hosts the opt-in covers per D1; when it is unset, the owner message says so and names the adoption guide section, and no other agent starts in agy's place (D2). Accept: `TestInitShipsHerdrCoordinatorLaunches` literals updated and passing.
- [x] 2.2 `docs/adoption.md` *Unattended agy runs started by a coordinator* (premise: line 269 "A coordinator running under the herdr app", line 273 the opt-in paragraph): name the hosts per D1; add the environment trap: the variable must be in the environment the host started the coordinator with; under the herdr app a shell profile edited after the core started changes nothing until `hc server restart --fresh` runs from a terminal outside herdr whose `printenv ATEAM_AGY_UNATTENDED` prints `1`, then a new coordinator terminal opens. Accept: the guide literals in `coordinator_test.go` pass.
- [x] 2.3 Spec delta; `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: not needed (prose literals only, no logic). Gate files changed: none.
  Evidence at 0a7d2b7: `task verify` exit 0 on a clean tree; `ateam doctor --check` (go run at that head) exit 0, warnings only (installed hook binary older than HEAD; one shared forge token). Mutation (cp + SHA-256 backup, restored and hash-matched): dropping ", and start no other agent in agy's place" from the skill, and `--fresh` from the guide, each failed `TestInitShipsHerdrCoordinatorLaunches` with its `lacks` message (`detection`, twice).

## 3. Close

- [x] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
