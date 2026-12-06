# Proposal: agents-docs-links-478
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:2b062498766d

## Track

`quick`: wording in `.agents/README.md`, `.agents/protocol.md`, `AGENTS.md`, their shipped copies in `internal/bootstrap/templates.go`, and the wording test that pins shipped text. It adds no Requirement, changes no spec, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. How `.agents/README.md` lists the contracts** (recommended: name all five). The paragraph that links the developer, reviewer and architect contracts also links the coordinator contract (routes work, stops at every owner gate) and the judge contract (one ruling in hold-my-beer mode), so a reader finds every role from one place. The shipped README's `.agents/contracts/{developer,reviewer}.md` line names all five too, since `ateam init` writes all five. The other option links them in this repository's README only.
- **D2. What "What `ateam doctor` Checks" adds** (recommended: two items, one for what fails `--check`, one for what only warns). The fail item names the verify target, the MCP schema budget, the hook-latency ceiling and the version pin; the warn item names unarchived OpenSpec changes, merge-method docs, deprecated policy keys, reference tiers, host models and manifests, relative command paths, forge token and commit-status access, and Codex hook trust. A reader learns every check exists without a paragraph each. The other option adds one line pointing at `ateam doctor` JSON output.

## Why

#478, from the whole-repository review at `review/whole/2026-11-28-7629666` (non-blocking): the coordinator contract is reachable only through the `coordinate` skill and the judge contract is linked nowhere; the doctor list stops at the seven parity checks; an unquoted `__pycache__` renders as bold "pycache" in four copies of the adoption-scope paragraph; `protocol.md` has a doubled blank line before *Test-to-spec attribution* and none before § 4; `AGENTS.md` names three agents where the README names four (Antigravity).

## What Changes

1. D1 and D2 in `.agents/README.md`; D1's contract line in the shipped README.
2. `__pycache__` in backticks in `.agents/README.md`, `.agents/protocol.md` and the shipped `AGENTS.md` and protocol.
3. `protocol.md` blank-line slips fixed.
4. `AGENTS.md` *What this is for* names Antigravity (`agy`).
5. The wording test pins the backticked `__pycache__` in the shipped `AGENTS.md` and protocol, and all five contracts in the shipped README.

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** other drift (#617 holds protocol Gate 1 and README skill counts); making the repository and shipped README identical; a lint for unquoted underscores.

## Definition of Done

- `go test ./internal/bootstrap` green; a mutation restoring the unquoted `__pycache__` in the shipped protocol gives `detection`.
- `task verify`, `ateam doctor --check` green.
