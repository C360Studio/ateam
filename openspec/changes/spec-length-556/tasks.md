# Tasks: spec-length-556

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `internal/state/openspec.go:754` `reviewabilityWarnings` and its caller at `:714`: an over-long delta Requirement from `deltaLengthWarnings` (`:137`) is a failure line (no `warning:` prefix) and `CheckOpenSpec` returns exit 1 after printing every such line; scenario-step lines stay warnings. Accept: `TestDeltaSpecLengthWarnings` (`internal/state/decisions_test.go:87`) expects exit 1 for ADDED and MODIFIED at 501 characters and exit 0 at 500, for REMOVED and for a 61-word step; `task mutate:check` reports `detection` with the exit-1 branch removed.
- [ ] 2.2 `docs/daily-use.md:40` and the `maxRequirementChars` comment (`openspec.go:79`): the Requirement length now fails. Accept: `grep -n '500 characters' docs/daily-use.md` reads as a failure.
- [ ] 2.3 Run `task verify`, `ateam doctor --check` and `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge on the coordinator's message.
