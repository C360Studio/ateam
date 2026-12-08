## ADDED Requirements

### Requirement: Subscription usage readings

The board SHALL serve `GET /api/usage` as a protected read under the same loopback-or-token rule as other board reads. It SHALL list the hosts `claude`, `codex`, `antigravity` and `gemini`, each either `ok` with its windows exactly as the host reported them and the time of the reading, or `unknown` with a reason and no figure. A missing, unreadable or unparseable source, or a figure outside its range, SHALL yield `unknown`, never `0`.

#### Scenario: Antigravity reading

- **WHEN** `agy usage --json` exits 0 with groups of buckets carrying `window`, `remaining_fraction` between 0 and 1 and `reset_time`
- **THEN** `antigravity` is `ok`, labelled `documented`, with one window per bucket carrying its group, window, remaining fraction and reset time, and `read_at` the time the command returned
- **AND** a `reset_time` at the Unix epoch is omitted, and a second request within 60 seconds reuses the reading without running the command again

#### Scenario: Codex reading from the latest usage event

- **WHEN** the newest-modified `rollout-*.jsonl` under `$CODEX_HOME/sessions` (default `~/.codex/sessions`) that holds a `token_count` event with non-null `rate_limits` is read
- **THEN** `codex` is `ok`, labelled `observed format`, with its primary and present secondary windows carrying `used_percent`, `window_minutes` and reset time, its plan type, and `read_at` the event's own timestamp
- **AND** no other content of the file appears in the response, and ateam makes no network call and reads no credential of its own to obtain any reading

#### Scenario: Unknown readings

- **WHEN** `agy` is absent, fails, exceeds 10 seconds or prints output that does not parse, or no Codex usage event exists, or a fraction or percent is outside its range
- **THEN** that host is `unknown` with a reason and carries no window, figure or `read_at`
- **AND** `claude` is `unknown` until an authorized source exists, and `gemini` is always `unknown`
