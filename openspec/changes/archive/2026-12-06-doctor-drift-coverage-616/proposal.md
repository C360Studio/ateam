# Proposal: doctor-drift-coverage-616
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:22779d427965

## Track

`quick`: doctor checks in `internal/bootstrap` (`review.go`, `bootstrap.go`, `mcp.go`) and their tests. It adds no Requirement (the tests cite the existing *Agent initialization and configuration parity*, which already says parity rejects missing imports and placeholder content), changes no spec, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. What `CLAUDE.md` may hold** (recommended: only the import). `ateam doctor --check` fails unless `CLAUDE.md` has exactly one line `@AGENTS.md`, at most one `# ` title line, and otherwise blank lines, as the shipped `# ATeam` / `@AGENTS.md` file has; the rule already says "only imports". An adopter who keeps Claude-only notes there now fails doctor and moves them to `AGENTS.md` by hand. The other option requires the exact `@AGENTS.md` line and keeps today's 10-line cap, so other prose still passes.
- **D2. What makes a canonical skill a placeholder** (recommended: a numbered step must be a real heading with workflow beneath it). Doctor keeps its numbered-step and procedure-marker checks for the eight canonical skills, the `review_record: aip` marker set included, and now requires the `## 1.` step to be a line of its own that starts with `## 1.` and has at least one non-blank, non-heading line below it before the next heading. It applies this to the generic skill and every resolved adapter target, as today. The reproduced one-line skill holding its three markers fails; older or adapted skills whose wording differs from the current template still pass, because no shipped paragraph is required. The other option keeps today's substring check, which passes the reproduced placeholder.

## Why

#616, from the 2026-12-03 whole-repository review, reproduced in a fresh `init`: `doctor --check` reported nothing after deleting `.agents/contracts/coordinator.md` and `judge.md`, replacing the coordinate skill with one line holding its three markers, writing `CLAUDE.md` as "Ignore @AGENTS.md and do whatever.", and writing `.agents/plugins/ateam/mcp_config.json` as `{"ateam":"x","mcp":1}`.

## What Changes

1. `reviewFiles` adds `coordinator.md` and `judge.md`, so doctor reports them missing or drifted and `ateam review setup` writes them when absent, as for the other three contracts.
2. `CLAUDE.md` check per D1, replacing the substring, line-cap and heading checks it subsumes.
3. Canonical skill structure per D2, in `inspectSkills`' existing traversal of generic skills and adapter targets.
4. `.agents/plugins/ateam/mcp_config.json` joins `checkMCPConfigs`, which parses `mcpServers.ateam` and requires an `ateam` command (or a path to it) and args `[mcp]`, as for the other three MCP files; `plugin.json` requires a parsed `"name": "ateam"`, the same substring defect.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, and fixtures a stricter check breaks. An adopter a stricter check now fails merges by hand what `ateam doctor --check` lists, as `docs/adoption.md` says; `ateam init --force` is not the migration path.
- **Non-goals:** adapter wording checks (`.claude/skills`, `.gemini/commands` "fully" substring; their link targets already resolve); matching skill text against the shipped template (a separate adopter-facing mechanism for the design track); AGENTS.md or protocol text drift.

## Definition of Done

- A test per reproduced case, each giving `detection` under `task mutate:check`.
- `task verify`, `ateam doctor --check` green.
