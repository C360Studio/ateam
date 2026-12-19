# Design: usage-command-806

## Context

Opened in this run at `ceafac5`:

- `internal/usage/usage.go:79` `Reader.Read` returns the `Report` that `internal/web/server.go:819` `handleUsage` encodes; `:92` `readAll` fixes the host order and the constant `gemini` entry. `:22` `Window` carries either `RemainingFraction` (Antigravity) or `UsedPercent` (Claude Code, Codex).
- `internal/usage/claude.go:21` names Claude Code's windows `five_hour`, `seven_day` and `spend_limit`, and `readClaude` already drops a window whose reset has passed. `internal/usage/codex.go` `parseCodexLimits` names windows `primary` and `secondary` with `window_minutes`, and keeps one whose reset has passed. Antigravity names them `weekly` and `5h` inside a group.
- `cmd/ateam/main.go:68` dispatches top-level commands; `:592` `runStateNext` prints `NextResult.Format()` (`internal/state/next.go:467`), and `internal/mcpserver/server.go:500` returns the same text. Requirement *Prefix-clean coordinator invocations* requires the two to match.
- `internal/state/queuecheck.go:35` `MilestoneSnapshot` already holds each open milestone's `OpenIssues` and `ClosedIssues`, or `Unavailable` with a reason; a missing snapshot is a forge never read. No new forge call is needed.
- `cmd/ateam/main.go:583` embeds `NextResult` in the `ateam state` JSON, so a new field there would change that output.
- `ui/src/lib/usage.ts:54` lists four hosts for a failed request and is shared with the token panel; `ui/e2e/usage.spec.ts` expects a Gemini CLI row from the real server.
- In flight: PR #809 adds `Window.Disabled` (no figure, no reset time); PR #810 changes how Codex logs are read. Both modify Requirement *Subscription usage readings*; read at `d412915` and `32814ae`.

## Goals / Non-Goals

**Goals:** one command that answers "how much have I used", and milestone progress beside the next issue, as plain text.

**Non-goals:** as in `proposal.md`.

## Decisions

**D1. Where the text is built.** (a) *Recommended:* a formatter in `cmd/ateam/usage.go`, with the bar in `internal/state` where the milestone lines need it; `cmd/ateam` already imports both packages. Cost: one small file. Forecloses nothing. (b) The formatter in `internal/usage`: the bar must then be duplicated or `internal/state` must import the usage readers. Adopter seam: run `ateam usage` in any folder; doing nothing changes nothing.

**D2. One scale.** (a) *Recommended:* text prints used percent for every host: `used_percent` as given, or `(1 - remaining_fraction) * 100`, rounded to the nearest whole percent, above 100 kept. The bar has 20 cells, rounded to the nearest and clamped to 0-20. JSON keeps the host's quantity. (b) Each host's own quantity, as the board does: the same bar then means opposite things on adjacent lines. Adopter seam: a script reads the JSON, never the text.

**D3. Window names.** (a) *Recommended:* `five_hour`, `5h` and 300 minutes print `5-hour`; `seven_day`, `weekly` and 10080 minutes print `weekly`; another Codex length prints in days, hours or minutes; any other name prints as given, after its group when it has one. (b) Print the hosts' names: Codex's `primary` does not say which limit it is.

**D4. A reset that has passed.** (a) *Recommended:* text prints `unknown (reset passed at Dec 21 14:05)`, with no bar or percent; JSON is unchanged. The reset itself explains the expiry, and an old percentage would add a second reading of the same line. Blast radius: Codex in practice, and Antigravity only if its own output is late. (b) Print the figure: it describes a window that has ended. (c) Make the reader report it unknown: it changes what `/api/usage` serves and #810 is rewriting that code.

**D5. Times.** Reset times print in the machine's local time as `Dec 21 14:05`, since a five-hour limit needs the hour. Alternative: date only, as the issue's example shows; it cannot tell when a five-hour limit resets. The text prints no reading age: `--json` carries `read_at`, which is what #808's freshness check reads.

**D9. Missing values.** (a) *Recommended (judge ruling, PR #812 comment 7870089750):* each line takes the first case that applies. An unknown host prints `unknown` and the report's reason. A disabled window prints `disabled`. A window with no figure prints `unknown (usage not reported)`. A window whose reset has passed prints as in D4. A valid figure with no reset time prints its bar and percent with `reset unknown (time not reported)`, which Antigravity's unused limits reach today. (b) A bare `unknown`: #806 requires the reason.

**D6. Milestone lines.** (a) *Recommended:* a `State` method returns the block, and the CLI and MCP `next` both append it after `Format()`. `NextResult`, the status JSON and the pickup line are unchanged. (b) A field on `NextResult`: it adds the list to the status JSON, where `forge_milestones` already holds it. Adopter seam: the new lines follow the existing ones, so a reader of `milestone:` and `next:` lines is unaffected.

**D7. Dropping `gemini`.** (a) *Recommended:* remove the entry from `readAll`, and update the server test and the browser journey that expect it. `ui/src` stays as it is. The token report keeps its own `gemini` entry, a separate Requirement #807 removes. (b) Filter it in the command only: `--json` and `/api/usage` would then differ.

**D8. Spec delta over two changes in flight.** The *Subscription usage readings* delta is written on the text that Requirement will have once #809 and #810 are archived as proposed, so approving it now does not need a second approval if they land as they stand. Alternative: write it on today's text; it must then change, and be approved again, after each merge. If either lands with different text (#810 has no approval yet), the delta is rebuilt from `main` and goes back for approval.

## Risks / Trade-offs

- Each run is a cold read, since nothing is kept between processes: `agy` takes 1 to 3 s (10 s at most), and the Codex logs about 90 s on the owner's machine until #810 lands (its proposal measures under 0.1 s after). This change therefore must not merge before #810.
- A reading that is old but whose limit has not reset prints like a fresh one; only `--json` shows its time.
- GitHub counts pull requests placed in a milestone in the same two numbers; the line reports the forge's count.
- Block characters need a UTF-8 terminal, which the issue's example assumes.

## Migration Plan

None. `/api/usage` loses one constant entry; its known reader is ateam's own board.

## Open Questions

None beyond the decisions above.
