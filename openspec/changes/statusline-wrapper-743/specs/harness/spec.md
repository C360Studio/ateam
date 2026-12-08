## ADDED Requirements

### Requirement: Claude Code status line wrapper

Only `ateam statusline install` SHALL install the wrapper, replacing only the `statusLine` command in `~/.claude/settings.json` with one carrying the user's command. `ateam statusline run` SHALL leave that command's output and exit status unchanged while caching the reading. `ateam statusline uninstall` SHALL restore the file byte for byte, or refuse without writing.

#### Scenario: Install and uninstall round trip

- **WHEN** a user runs `ateam statusline install` and then `ateam statusline uninstall` on a settings file with or without a `statusLine`
- **THEN** the file after uninstall is byte-identical to the file before install, and installing twice equals installing once
- **AND** `ateam init`, `ateam doctor` and an upgrade never write the `statusLine` setting

#### Scenario: Wrapper passes the user's status line through

- **WHEN** Claude Code runs the wrapper with a session payload on stdin
- **THEN** the wrapper's stdout and exit status equal those of the user's command run with the same stdin, also when the payload is invalid or the cache cannot be written
- **AND** with no user command the wrapper prints nothing and exits 0

#### Scenario: Readings from several sessions

- **WHEN** sessions report `rate_limits` windows in any order
- **THEN** for each window the cache keeps the figure with the later `resets_at`, or with equal `resets_at` the higher `used_percentage`, with the time it was first seen
- **AND** a session repeating an older figure changes neither the kept figure nor its time

#### Scenario: Uninstall refuses a changed status line

- **WHEN** the `statusLine` command is not a wrapper ateam wrote
- **THEN** `ateam statusline uninstall` exits non-zero, names the current command and leaves the file unchanged

## MODIFIED Requirements

### Requirement: Subscription usage readings

The board SHALL serve `GET /api/usage` as a protected read under the same loopback-or-token rule as other board reads. It SHALL list the hosts `claude`, `codex`, `antigravity` and `gemini`, each either `ok` with its windows exactly as the host reported them and the time of the reading, or `unknown` with a reason and no figure. A missing, unreadable or unparseable source, or a figure outside its range, SHALL yield `unknown`, never `0`.

#### Scenario: Antigravity reading

- **WHEN** `agy usage --json` exits 0 with groups of buckets carrying `window`, `remaining_fraction` between 0 and 1 and `reset_time`
- **THEN** `antigravity` is `ok`, labelled `documented`, with one window per bucket carrying its group, window, remaining fraction and reset time, and `read_at` the time the command returned
- **AND** a `reset_time` at the Unix epoch is omitted, and a request less than 60 seconds after a reading reuses it without running the command again, and concurrent requests share one run

#### Scenario: Codex reading from the latest usage event

- **WHEN** the `rollout-*.jsonl` files under `$CODEX_HOME/sessions` (default `~/.codex/sessions`) hold `token_count` events with non-null `rate_limits`
- **THEN** the event with the greatest timestamp across all files is selected, ties going to the greater relative file path and then the later line, whatever the files' modification times or walk order
- **AND** `codex` is `ok`, labelled `observed format`, with its primary and present secondary windows carrying `used_percent` as given (above 100 kept), `window_minutes` and reset time, its plan type, and `read_at` the event's own timestamp
- **AND** when that selected event is malformed, `codex` is `unknown`, never an older reading
- **AND** no other content of the file appears in the response, and ateam makes no network call and reads no credential of its own to obtain any reading

#### Scenario: Unknown readings

- **WHEN** `agy` is absent, fails, exceeds 10 seconds or prints output that does not parse, or a Codex log cannot be read or holds a usage event whose timestamp does not parse, or no Codex usage event exists, or an Antigravity fraction is outside 0–1 or a Codex percent is negative, missing or not a number
- **THEN** that host is `unknown` with a reason and carries no window, figure or `read_at`
- **AND** `claude` is `unknown` when no unexpired status line reading is cached, and `gemini` is always `unknown`

#### Scenario: Claude Code reading from the status line cache

- **WHEN** the status line wrapper has cached at least one `rate_limits` window whose `resets_at` has not passed
- **THEN** `claude` is `ok`, labelled `documented`, with each unexpired window named as Claude Code names it, carrying `used_percent` and reset time, and `read_at` the oldest time a shown figure was first seen
