# Tasks: gate-instruction-docs-606

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Classifier (premise `internal/review/gate.go:837-847`, callers `:866`, `:889`, `:899`): rename `gateIsDoc` to exported `IsDocument` with the D1 family. Accept: a table test over every member (root and nested `AGENTS.md`/`CLAUDE.md`, protocol, rules index, a skill and its adapter under both roots, contracts, `.claude/agents/`) and non-member (`docs/x.md`, `.agents/README.md`, `openspec/config.yaml`, `README.md`) with literal expectations.
- [ ] 2.2 Status copy (premise `internal/state/commitstatus.go:574`, `:602`, `:620`, `:646-653`): call `review.IsDocument`, delete `statusIsDoc`. Accept: a `commitstatus_test.go` case where a commit after the record edits `AGENTS.md` leaves `ateam/review-record` `pending`.
- [ ] 2.3 Gate scenarios (premise `internal/review/gate_test.go:621`, `:1319`): a PR changing only `AGENTS.md`, and one changing only a non-review skill, is a code PR needing a record on GitHub and Gitea.
- [ ] 2.4 Text (premise `.agents/protocol.md:89`, `.agents/rules-index.md:41`, `internal/bootstrap/templates.go:765,767`, `docs/model-review.md:138`): name the family. Accept: `ateam doctor --check` row parity; bootstrap tests green.
- [ ] 2.5 `task mutate:check` dropping each of the `AGENTS.md`, protocol and `.agents/skills/` exclusions in turn: `detection`. `task verify`, `ateam doctor --check`, `ateam bench --selftest` green.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
