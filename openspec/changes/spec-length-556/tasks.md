# Tasks: spec-length-556

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 `internal/state/openspec.go:754` `reviewabilityWarnings` and its caller at `:714`: an over-long delta Requirement from `deltaLengthWarnings` (`:137`) is a failure line (no `warning:` prefix) and `CheckOpenSpec` returns exit 1 after printing every such line; scenario-step lines stay warnings. Accept: `TestDeltaSpecLengthWarnings` (`internal/state/decisions_test.go:87`) expects exit 1 for ADDED and MODIFIED at 501 characters and exit 0 at 500, for REMOVED and for a 61-word step; `task mutate:check` reports `detection` with the exit-1 branch removed.
- [x] 2.2 `docs/daily-use.md:40` and the `maxRequirementChars` comment (`openspec.go:79`): the Requirement length now fails. Accept: `grep -n '500 characters' docs/daily-use.md` reads as a failure.
- [x] 2.3 Run `task verify`, `ateam doctor --check` and `ateam bench --selftest`.

## 3. Review round 1 (REQUEST CHANGES at b63731d, PR #583 comment 7358728358)

- [x] 3.1 P2: measure the Requirement as OpenSpec 1.14.3's `extractRequirementBody` does before failing on it. Invariant: spec-check fails only on a body OpenSpec's archive validator would measure over 500. Sibling paths of that invariant: fenced lines (reported), `**Name**:` metadata beside text (reported) and metadata-only bodies, a fence opened after 4+ spaces (OpenSpec opens on any indentation, unlike `testspec.EachUnfencedLine`), and a fenced `##`/`###`/`####` line, which split the Requirement in `ParseSpecMarkdown` but not in OpenSpec. `requirementBody` and `openspecFenceMask` (`internal/state/openspec.go`) measure; `parseSpecBlocks` keeps the board's `Statement` text unchanged and stops treating a fenced heading as structure (no current spec has one). Accept: `TestDeltaSpecLengthWarnings` covers each sibling; OpenSpec 1.14.3's own reader gives the same lengths for every fixture; `task mutate:check` reports `detection` for the fence skip, the metadata split, the metadata-only fallback and the fenced `###` rule.
- [x] 3.2 Run `task verify`, `ateam doctor --check` and `ateam bench --selftest`.

## 4. Close

- [ ] 4.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge on the coordinator's message.
