# Tasks: gate-instruction-docs-606

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 Classifier (premise `internal/review/gate.go:837-847`, callers `:866`, `:889`, `:899`): rename `gateIsDoc` to exported `IsDocument` with the D1 family. Accept: a table test over every member (root and nested `AGENTS.md`/`CLAUDE.md`, protocol, rules index, a skill and its adapter under both roots, contracts, `.claude/agents/`) and non-member (`docs/x.md`, `.agents/README.md`, `openspec/config.yaml`, `README.md`) with literal expectations. Evidence: `IsDocument` in `internal/review/gate.go`; `TestIsDocument` (21 literal cases).
- [x] 2.2 Status copy (premise `internal/state/commitstatus.go:574`, `:602`, `:620`, `:646-653`): call `review.IsDocument`, delete `statusIsDoc`. Accept: a `commitstatus_test.go` case where a commit after the record edits `AGENTS.md` leaves `ateam/review-record` `pending`. Evidence: `statusIsDoc` deleted; `TestRecordStillCurrent` case `agent instruction files are code (#606)` (AGENTS.md and a handoff skill after the record: false).
- [x] 2.3 Gate scenarios (premise `internal/review/gate_test.go:621`, `:1319`): a PR changing only `AGENTS.md`, and one changing only a non-review skill, is a code PR needing a record on GitHub and Gitea. Evidence: `TestGateGitea` cases `AGENTS.md is code (#606)`, `a skill other than review-pr is code (#606)`, `record then an AGENTS.md commit (#606)` on both forges.
- [x] 2.4 Text (premise `.agents/protocol.md:89`, `.agents/rules-index.md:41`, `internal/bootstrap/templates.go:765,767`, `docs/model-review.md:138`): name the family. Accept: `ateam doctor --check` row parity; bootstrap tests green. Evidence: protocol § 4, rules-index row, both `templates.go` rows, `docs/model-review.md`; `ateam doctor --check` exit 0, `violations: null`; `go test ./internal/bootstrap` ok; `AGENTS.md` 15,837 bytes.
- [x] 2.5 `task mutate:check` dropping each of the `AGENTS.md`, protocol and `.agents/skills/` exclusions in turn: `detection`. `task verify`, `ateam doctor --check`, `ateam bench --selftest` green. Evidence: `task mutate:check` on `TestIsDocument` dropping the `AGENTS.md`, `.agents/protocol.md` and `.agents/skills/` exclusions: `verdict: detection` each; on `TestRecordStillCurrent`, restoring the old document rule for `AGENTS.md` and a skill at `commitstatus.go:603`: `verdict: detection`.

## 3. Close

- [x] 3.1 Archive this change after the approving review record. Evidence: approving record by codex (gpt-6-astra, medium) at e04ac5c, PR #629.
