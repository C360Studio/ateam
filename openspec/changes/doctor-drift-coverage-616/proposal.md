# Proposal: doctor-drift-coverage-616
Approved-by:

## Track

`quick`: doctor checks in `internal/bootstrap` (`review.go`, `bootstrap.go`, `mcp.go`) and their tests. It adds no Requirement (the tests cite the existing *Agent initialization and configuration parity*, which already says parity rejects missing imports and placeholder content), changes no spec, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. What `CLAUDE.md` may hold** (recommended: only the import). `ateam doctor --check` fails unless `CLAUDE.md` has a line that is exactly `@AGENTS.md` and every other non-blank line is one `# ` title, as the shipped `# ATeam` / `@AGENTS.md` file has; the rule already says "only imports". An adopter who keeps Claude-only notes there now fails doctor and moves them to `AGENTS.md`. The other option requires the exact `@AGENTS.md` line and keeps today's 10-line cap, so other prose still passes.
- **D2. How strictly doctor checks the eight canonical skills** (recommended: shipped text, additions allowed, except `ponytail` and `preflight`). Each of `coordinate`, `design`, `handoff`, `pickup`, `prepare` and `review-pr` must contain every paragraph of the body `ateam init` writes for this repository (the `review_record: aip` variant included), the rule the five contracts already follow, so a one-line skill holding the three markers fails as `missing or drifted`. `ponytail` and `preflight`, which adopters adapt to their language (this repository's own copies differ from the shipped ones), keep today's marker check. An adopter whose older `init` wrote different text for those six now fails doctor until `ateam init --force` or a hand merge. The other option keeps the marker check for all eight and leaves the one-line case unchecked.

## Why

#616, from the 2026-12-03 whole-repository review, reproduced in a fresh `init`: `doctor --check` reported nothing after deleting `.agents/contracts/coordinator.md` and `judge.md`, replacing the coordinate skill with one line holding its three markers, writing `CLAUDE.md` as "Ignore @AGENTS.md and do whatever.", and writing `.agents/plugins/ateam/mcp_config.json` as `{"ateam":"x","mcp":1}`.

## What Changes

1. `reviewFiles` adds `coordinator.md` and `judge.md`, so doctor reports them missing or drifted and `ateam review setup` writes them when absent, as for the other three contracts.
2. `CLAUDE.md` check per D1, replacing the substring, line-cap and heading checks it subsumes.
3. Canonical skill drift per D2, reusing the contracts' paragraph match against `templateFiles(root)`.
4. `.agents/plugins/ateam/mcp_config.json` joins `checkMCPConfigs`, which parses `mcpServers.ateam` and requires command `ateam` and args `[mcp]`, as for the other three MCP files; `plugin.json` requires a parsed `"name": "ateam"`, the same substring defect.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, and fixtures a stricter check breaks.
- **Non-goals:** adapter wording checks (`.claude/skills`, `.gemini/commands` "fully" substring; their link targets already resolve); `ponytail` and `preflight` text; AGENTS.md or protocol text drift.

## Definition of Done

- A test per reproduced case, each giving `detection` under `task mutate:check`.
- `task verify`, `ateam doctor --check` green.
