# Tasks: red-caveat-751

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:be175964442b, option (a) (PR #752 ruling comment 7534598097).

## 2. Implementation

- [x] 2.1 Per the approved option, narrow `redWordRe` (premise `internal/state/openspec.go:220`) and update the `ClassifyTaskLine` comment (`:237-238`). Accept: a table test with literal expected markers for each row of the spec delta's four scenarios, plus lower-case marker-word prose rows with no caveat and a row with the capital word inside backticks that still raises the caveat; mutation restoring the old regex gives `detection`.
- [x] 2.2 Generated-check decision recorded (examples suffice: one regex, one word, both cases and each removed word covered); `task verify` and `ateam doctor --check` green; evidence recorded here.
  Evidence (implementation commit): `TestRedCaveatOnlyFromMarkerWord` rows with literal markers: failure-handling prose, the failing-check prose, lower-case colour word and capitalised `Red` → none; `1.5` marker-word task, the capital word inside backticks, and the `Hold:` form → one caveat each; existing `TestOpenSpecQueueAndCheck`, `TestHoldMarkerNamesItsLeadingCaveat`, `TestBlockedCaveatOnlyFromHoldLine` unchanged and passing. `task mutate:check` on `internal/state/openspec.go:220`: old regex restored → `detection` (capitalised `Red` row); case-insensitive marker word → `detection` (same row); first-line rule never matching → `detection` (backtick row); file SHA-256 `e4066a0e…5a61` unchanged after. Generated checks: not used; the rule is one fixed word with one case rule, and the rows cover each removed word, each case form (lower, capitalised, upper), the backtick boundary and the unchanged `Hold:` path. `ClassifyTaskLine` has one caller (`openspec.go:330`). Not covered: the `HALT`/`WONTDO` word rules (non-goal).

## 3. Close

- [x] 3.1 After the approving review record (codex (gpt-6-astra, medium), APPROVE at 04c88de, PR #752 comment 7534799273): apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
