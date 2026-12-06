# Proposal: coordinate-host-625
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:0027b0453ae8

## Track

`quick`: instruction text and one ADR table only. It adds no Requirement and touches no capability under `openspec/specs/`, adds no command, flag, file or setting (the shipped template text changes, its surface does not), and touches no gate file, boot path or durability path. Files: `.agents/skills/coordinate/SKILL.md`, `.agents/contracts/{coordinator,judge}.md`, `internal/bootstrap/templates.go`, `docs/adr/0003-roles-and-routes.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The coordinator decides "no launch tool" from the host ateam detects, not from `ATEAM_HOST` alone** (recommended). The skill's step 2 sentence becomes: put the prompt in the owner message when the detected host has no launch tool, the host being `ATEAM_HOST` when set, else `t3code`, `herdr-cli`, `herdr` or `enjoy` from their markers (`T3CODE_THREAD_ID`; `HERDR_ENV=1` with `HERDR_PANE_ID`; `HC_TERMINAL_ID`; `ENJOY_MCP_ENDPOINT`), else `cli`. A coordinator in a herdr terminal with no `ATEAM_HOST` then launches the developer itself instead of handing you the prompt. Alternative: say only "the detected host resolves to `cli`", shorter but leaving the coordinator no way to tell which host that is.
- **D2. The default effort for developer, coordinator and judge runs moves from `high` to `mid` (Claude/Codex/Gemini `medium`); the tier stays `frontier`** (recommended). ADR 0003 § 2 is amended (status line names #625), and the skill and the coordinator and judge contracts, with their shipped template copies, say `frontier` tier, `mid` band. Coordinators then launch developers at medium, as you run today, and reviewers are not forced to high. The `architect` row stays `frontier` / `high`. Alternatives: (b) keep ADR 0003 at `high` and have the skill and contracts stop restating it, pointing to the ADR only, which removes the drift but keeps launching at high; (c) also move `architect` to `mid`.

## Why

#625, found in dogfooding 2026-12-03: a coordinator in herdr terminal t17 read "or `ATEAM_HOST` is unset" (`.agents/skills/coordinate/SKILL.md:18`, template `internal/bootstrap/templates.go:416`) literally and handed the #604 developer prompt to you, while `detectHost` (`cmd/ateam/reviewlaunch.go:62-76`) treats `ATEAM_HOST` as an override and detects herdr from `HC_TERMINAL_ID`. Separately, ADR 0003 § 2 (`docs/adr/0003-roles-and-routes.md:39-43`) sets `frontier` / `high`, restated in the skill (lines 18, 34) and the coordinator and judge contracts, while you daily-drive opus at medium.

## What Changes

1. Skill step 2's fallback sentence per D1, in `SKILL.md` and its template copy.
2. Per D2: ADR 0003 § 2 table rows and status line; the skill's two restatements (developer route, judge start); `coordinator.md:11` and `judge.md:17`; the four matching template strings.

## Scope & Non-Goals

- **In-bounds:** the files named under Track.
- **Non-goals:** `detectHost` and the host manifests (correct today); the `workhorse` conditions in ADR 0003 § 2; `.agents/review-policy.json` (routes no role by default band); the architect contract unless you pick (c).

## Definition of Done

- Skill, contracts and templates agree with `detectHost` and the ruled default; `ateam doctor --check` parity green (template ↔ canonical copies).
- `task verify`, `ateam bench --selftest` green; change archived per the Close rule.
