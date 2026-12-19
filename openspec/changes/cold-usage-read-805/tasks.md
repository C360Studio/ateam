# Tasks: cold-usage-read-805

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Scan for usage only (premise `internal/usage/codex.go:160` `scanCodexFile` calls `readMeta` and `readTokens` on every file through a 4 KB buffer). Accept: the usage scan of a file whose header and a non-usage line are damaged returns its usage event and no folder, total or damage; the token scan still reports that damage (existing token tests unchanged).
- [ ] 2.2 Visit newest-modified first and stop (premise `internal/usage/codex.go:106` `selectCodexFiles` scans every file). A file whose modification time cannot be read makes the host `unknown`, as one that cannot be opened does today. Accept, with modification times set by the test and hand-set expected values: the #742 counterexample (a 10:00 event with an append at 10:10, against a 10:05 event) reads 10:05; a damaged file modified 3 s before the latest event leaves the reading `ok`, and one modified 1 s before makes it `unknown`; a tie at equal timestamps goes to the greater path; with no usage event every file is read. Mutants that stop at the first file with an event, drop the margin, or never stop are `detection`.
- [ ] 2.3 Many files: over 2,000 generated logs, a counted scan opens only the files the rule allows, and the reading is the hand-set latest. Generated check: random event times, with each file modified at or after its last event, compared with the greatest event the test generated; record the seeds and that both a stop and a read past an older event were reached.
- [ ] 2.4 Drop the memo from the usage read (premise `internal/usage/usage.go:95` passes `r.scanCodex`, `internal/usage/tokens.go:216`). Accept: the token memo test is unchanged. On the reported machine, record on #805 a cold Codex read and that the old and new scans agree on the same logs.
- [ ] 2.5 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.

## 3. Close

- [ ] 3.1 After merging `main`, rebuild the spec delta from `main`'s current Requirement (#804 changes the same one). After the approving review record, archive this change in a document-only commit.
