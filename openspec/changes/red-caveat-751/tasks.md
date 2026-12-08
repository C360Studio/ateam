# Tasks: red-caveat-751

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Per the approved option, narrow `redWordRe` (premise `internal/state/openspec.go:220`) and update the `ClassifyTaskLine` comment (`:237-238`). Accept: a table test with literal expected markers for each row of the spec delta's four scenarios, plus lower-case marker-word prose rows with no caveat and a row with the capital word inside backticks that still raises the caveat; mutation restoring the old regex gives `detection`.
- [ ] 2.2 Generated-check decision recorded (examples suffice: one regex, one word, both cases and each removed word covered); `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
