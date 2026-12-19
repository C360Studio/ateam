# Proposal: cold-usage-read-805
Approved-by:

## Track

`quick`: no design trigger applies. It adds one scenario to an existing Requirement in one capability (harness), adds no Requirement, setting, flag, command or exported surface, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The first usage read still reads every Codex log in full, but many at once, so it takes about 3 s instead of 90 s** (recommended). The figure and every "unknown" reason stay exactly as today. During those seconds it uses all processor cores. Alternative: read only the most recently changed logs, which takes under 1 ms; but a damaged older log would no longer make Codex read "unknown", a rule set by a judge's ruling on #742, and an account whose logs hold no usage figures would still need the full read.
- **The old board's per-run token counts get their own read and stay as slow as today on first load** (recommended). They are why every line is decoded, and #807 removes them. Opening that board therefore reads new log lines twice. Alternative: speed them up too (18 s measured for the scan); that is work on code about to be deleted.
- **Antigravity is asked at the same time as Codex is read, not after** (recommended). It takes 1.3 to 2.6 s here, which would otherwise be added on top. Its 10 s limit stays, so when `agy` hangs the page still waits up to 10 s. Alternative: shorten that limit; not part of this issue.

## Why

#805: the first `/api/usage` after `ateam serve` starts took 89.8 s with 8,109 Codex logs (10 GB). Measured on the issue: 91.7 s is the Codex scan, which reads one file at a time through a 4 KB buffer and decodes every line for the token counts. The same full read, done as proposed, took 2.5 to 5.0 s, with 4 to 12 workers and with the file cache on or bypassed.

## What Changes

1. `internal/usage/codex.go`: the usage read scans files concurrently, one worker per available processor, with a 256 KB buffer, and decodes only lines naming `token_count`. Selection and fault order are unchanged.
2. `internal/usage/usage.go`: the Codex and Antigravity reads run at the same time; usage and token scans keep separate per-file memos.
3. Tests and a benchmark that generate many small logs.

## Scope & Non-Goals

- **Non-goals:** the token counts' speed (#807 removes them), Antigravity's disabled limit (#804), the dashboard (#806), a cache kept across restarts, `agy`'s time limit.

## Definition of Done

- A cold read on the reported machine returns in under 5 s, with the figure recorded on #805.
- On those logs the old and new scans give the same Codex reading.
- The existing Codex tests pass unchanged; new tests cover many files, shown able to fail by mutation checks.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
