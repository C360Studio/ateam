# Proposal: usage-command-806
Approved-by:
Judged-by: codex (gpt-6.3-astra, medium) sha256:c559f3997648

## Track

`design`: it adds two spec Requirements and a command an adopting repository can run. It touches no gate file, boot path or durability path. Options are in `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **`ateam usage` shows every service as "used", so a fuller bar always means closer to the limit** (recommended). Antigravity reports what is left, so its "41% left" prints as "59% used"; the JSON output keeps each service's own number. Alternative: print "left" for Antigravity; then a full bar is good news on one line and bad news on the next.
- **A limit whose reset time has already passed reads "unknown", saying when it reset and giving no old figure** (recommended). Codex's newest reading can be days old, and after a reset it no longer says what is used. Alternative: print the old figure as if it were current.
- **Every missing value says why it is missing** (recommended): a service that could not be read, a limit with no usage reported, and a limit with no reset time reported each give their reason. Alternative: a bare "unknown"; shorter, but it does not tell you whether to act.
- **The text does not say how old a reading is** (recommended); the JSON output carries the time of each reading. Alternative: end every line with its age; longer lines, for something neither this issue nor the coordinator's message asks for.
- **Gemini CLI disappears from the report everywhere it is read** (your decision of 2026-12-19). The old board is not changed: until it is removed it may still name Gemini CLI when a usage request fails.
- **The next-issue command lists every open milestone, finished or not started, below its current answer** (recommended). Agents reading the same answer through the MCP server see the same lines. The counts are the forge's own, and may include pull requests placed in a milestone. Alternative: show only the milestone being worked on; shorter, but it does not answer "which milestones are open".
- **The usage command succeeds even when a service is unknown** (recommended); only a mistyped option fails. Alternative: fail when any service is unknown; that would fail for everyone who does not use all three.

## Why

#806: subscription usage can be read only through `ateam serve`, which the owner does not use and #807 removes, and no command says how far along the open milestones are.

## What Changes

1. New command `ateam usage [--json]`.
2. The usage report lists `claude`, `codex`, `antigravity`; `gemini` is dropped.
3. `ateam state next` and the MCP `next` action end with one progress line per open milestone, or say why there is none.
4. Help, README, `docs/daily-use.md`, `docs/adoption.md`, `docs/mcp.md`.

## Scope & Non-Goals

- **Non-goals:** colour, live refresh, a full-screen view, a new dependency, removing the server (#807), the coordinator's use of the output (#808), per-worktree token counts, any change under `ui/src`.
- Lands after #804 (disabled limits) and #805 (Codex read speed), and reads both through the same report.

## Definition of Done

- `ateam usage` prints one line per limit with bar, percent used and reset time; a disabled limit prints "disabled" with no bar, percent or reset time; a missing value prints "unknown" with its reason, never a number.
- `ateam usage --json` prints the report the usage endpoint serves.
- `ateam state next` prints each open milestone's bar and `<closed> of <total> closed`, and "unavailable" with a reason when milestones were not read.
- Mutation checks show the tests can fail; `task verify` and `ateam doctor --check` green; change archived per the Close rule.
