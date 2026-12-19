# Tasks: cold-usage-read-805

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Scan for usage only (premise `internal/usage/codex.go:160` `scanCodexFile` calls `readMeta` and `readTokens` on every file and reads through `bufio.NewReader`'s 4 KB buffer; `internal/usage/tokens.go:216` `scanCodex` serves both readers from one `codexMemo`). Accept: the usage scan of a file whose non-usage line and header are damaged returns its usage event and no folder, total or damage, while `Tokens` on the same `Reader`, called after `Read`, still reports that damage; a memo shared by both scans is a `detection` mutant.
- [ ] 2.2 Scan files concurrently (premise `internal/usage/codex.go:106` `selectCodexFiles` scans in a loop and returns the first fault in path order). Accept: a test whose scans block until two have entered completes, and a serial mutant fails it; over 2,000 generated logs the latest event, a timestamp tie and, of two faults, the first in path order are the hand-set ones, under `-race`.
- [ ] 2.3 Run the Codex and Antigravity reads together (premise `internal/usage/usage.go:92` `readAll` calls them in order). Accept: the report keeps the host order claude, codex, antigravity, gemini, and a test in which a fake `agy` finishes only once the Codex scan has started, and the Codex scan only once `agy` has, completes; a serial mutant fails it.
- [ ] 2.4 Benchmark a cold read over generated logs (no large fixture). On the reported machine, record on #805 the time of a cold `GET /api/usage` from the built binary, and that the old and new scans give the same reading on the same logs.
- [ ] 2.5 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.

## 3. Close

- [ ] 3.1 After merging `main`, rebuild the spec delta from `main`'s current Requirement (#804 changes the same one). After the approving review record, archive this change in a document-only commit.
