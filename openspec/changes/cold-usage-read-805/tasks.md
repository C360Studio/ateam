# Tasks: cold-usage-read-805

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [x] 2.1 Scan for usage only (premise `internal/usage/codex.go:160` `scanCodexFile` calls `readMeta` and `readTokens` on every file through a 4 KB buffer). Accept: the usage scan of a file whose header and a non-usage line are damaged returns its usage event and no folder, total or damage; the token scan still reports that damage (existing token tests unchanged).
- [x] 2.2 Visit newest-modified first and stop (premise `internal/usage/codex.go:106` `selectCodexFiles` scans every file). A file whose modification time cannot be read makes the host `unknown`, as one that cannot be opened does today. Accept, with modification times set by the test and hand-set expected values: the #742 counterexample (a 10:00 event with an append at 10:10, against a 10:05 event) reads 10:05; a damaged file modified 3 s before the latest event leaves the reading `ok`, and one modified 1 s before makes it `unknown`; a tie at equal timestamps goes to the greater path; with no usage event every file is read. Mutants that stop at the first file with an event, drop the margin, or never stop are `detection`.
- [x] 2.3 Many files: over 2,000 generated logs, a counted scan opens only the files the rule allows, and the reading is the hand-set latest. Generated check: random event times, with each file modified at or after its last event, compared with the greatest event the test generated; record the seeds and that both a stop and a read past an older event were reached.
- [x] 2.4 Drop the memo from the usage read (premise `internal/usage/usage.go:95` passes `r.scanCodex`, `internal/usage/tokens.go:216`). Accept: the token memo test is unchanged. On the reported machine, record on #805 a cold Codex read and that the old and new scans agree on the same logs.
- [ ] 2.5 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.

Evidence (run on this branch, 2026-12-19):

- Mutation (`task mutate:check`, `internal/usage/codex.go`), all `detection`: stop at the first file with an event (`TestCodexStopsWhenNoOlderFileCanWin`, and again by `TestCodexSelectHistories`), no margin, never stop, margin inclusive of 2 s, oldest first (`TestCodexManyFilesOpensOnlyCandidates`), tie without the path rule, decode every line (`TestCodexUsageScanIgnoresTokenDamage`).
- Decision: generated checks used. Rule: the reading is the greatest (time, path, line) event whenever no file is modified more than 2 s before its last event. Inputs: 1 to 8 files of 0 to 4 lines over 20 s, file times on even seconds, exact or later, shuffled order; the expected event comes from the generator, never from parsing. Run: `go test -run TestCodexSelectHistories -v ./internal/usage`, seeds 1 to 500, reached 367 early stops, 221 where the first file opened does not win, 40 with no event.
- Exploration: `go test -fuzz FuzzCodexSelectHistories` finds no failing input. A run can exit 1 with only `context deadline exceeded` when `-fuzztime` ends: 1 of 27 recorded 1 s runs here, and 1 of 50 of a control target holding none of this code, so it is the Go 1.26.4 fuzz engine's own limit. No CI job passes `-fuzz`; `task test:unit` runs the seed cases.
- Not covered: a file whose time was set back by more than 2 s (the stated assumption).

## 3. Close

- [ ] 3.1 After merging `main`, rebuild the spec delta from `main`'s current Requirement (#804 changes the same one). After the approving review record, archive this change in a document-only commit.
