# Proposal: cold-usage-read-805
Approved-by:
Judged-by: codex (gpt-6.3-astra, medium) sha256:4420c39901d7

## Track

`quick`: no design trigger applies. It changes scenarios of one existing Requirement in one capability (harness), adds no Requirement, setting, flag, command or exported surface, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Codex logs are read newest-changed first, and reading stops once no older log can hold a later figure** (recommended). Every usage read then takes under 0.1 s instead of 90 s, with nothing kept between calls. This reverses part of a judge's ruling on #742 and gives up one thing: a damaged log last changed before the latest figure no longer makes Codex read "unknown", because it is not opened. It relies on one fact: a log's modification time is never earlier than the figures in it. That held for all 7,613 logs with figures here; a tool that sets a log's time back would break it, and an older figure could then be shown, with its own older time. Alternative: read every log in full, several at once. That keeps the damage rule, but costs 2.5 to 5 s, all cores and 10 GB of reading on every call, including before each launch (#808).
- **An account whose Codex logs hold no usage figure at all still waits for every log to be read** (recommended), about 12 s for 10 GB, then reads "unknown". There is nothing to stop at, and a figure could be in any log. Alternative: also read several at once in that case, about 3 s; more code for a case not seen here. The owner answered this decision on 2026-12-19, passed on by the coordinator: "#805: accept 12 s, file the follow-up in Under consideration". The follow-up is #813.

## Why

#805: a cold usage read took 89.8 s with 8,109 Codex logs (10 GB), and `ateam usage` (#806) will start cold on every call. Measured on the issue: 91.7 s is the Codex scan, which reads every log and decodes every line. Today the read can fail outright: the #804 developer run reported an empty reply from `GET /api/usage` after 92 s on the real logs, past the server's 90 s write limit (`cmd/ateam/serve.go:19`).

I now recommend stopping early because the full read's cost returns on every call, and what it protects is small: a log last changed before the latest figure cannot hide a later one, so its damage does not put the figure in doubt. The #742 ruling rejected a different shortcut, taking the first log that has a figure, which returns the wrong one when a log with an older figure is appended to later. This rule reads on in that case. Replayed from 8,110 points in these logs' history, it gave the full read's answer every time and opened at most 49 logs.

## What Changes

1. `internal/usage/codex.go`: the usage read visits logs by modification time, newest first, and stops at the first one changed more than 2 s before the latest event found. The 2 s covers file systems that store coarse times. It decodes only lines naming `token_count`, through a larger buffer, and keeps no memo.
2. The per-run token counts keep their own full scan and memo, unchanged, until #807 removes them.

## Scope & Non-Goals

- **Non-goals:** faster reads when no log holds a usage figure (#813), `agy`'s 1.3 to 2.6 s and its 10 s limit, Antigravity's disabled limit (#804), the `ateam usage` command (#806), the token counts' speed.

## Definition of Done

- A cold Codex read on the reported machine is recorded on #805: under 5 s where the logs hold a usage figure, with the same reading as the old scan on the same logs. Logs with no usage figure are outside this bound (decision 2, #813).
- The existing Codex tests pass unchanged; new tests cover many logs, the stop rule and its margin, shown able to fail by mutation checks.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
