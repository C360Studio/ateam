## ADDED Requirements

### Requirement: Claude Code status line wrapper

Only `ateam statusline install` SHALL install the wrapper, replacing only the `statusLine` command in `~/.claude/settings.json` with one carrying the user's command. `ateam statusline run` SHALL leave that command's output and exit status unchanged while logging the reading. `ateam statusline uninstall` SHALL restore the file byte for byte, or refuse without writing.

#### Scenario: Install and uninstall round trip

- **WHEN** a user runs `ateam statusline install` and then `ateam statusline uninstall` on a missing settings file, or one with or without a `statusLine`, including an escaped command literal or a symlinked file
- **THEN** the settings are byte-identical to before install (a file install created is removed), a symlink stays a symlink, and installing twice equals installing once
- **AND** one embedded state carries the original command literal and whether the file and `statusLine` existed, and both running and restoring read it
- **AND** `ateam init`, `ateam doctor` and an upgrade never write the `statusLine` setting

#### Scenario: Uninstall refuses a changed status line

- **WHEN** any member of the installed `statusLine` differs from what install wrote, or ateam detects that the file changed after reading it, up to its final check before replacing it
- **THEN** `ateam statusline uninstall` exits non-zero with the reason and writes nothing
- **AND** edits to other settings made after install are kept by a successful uninstall
- **AND** a write by another program after that final check and before the replacement is not detected, and the command's help states this limit

#### Scenario: Install refused outside macOS

- **WHEN** `ateam statusline install` runs on an operating system other than macOS
- **THEN** it exits non-zero naming the unsupported platform and writes nothing

#### Scenario: Wrapper passes the user's status line through

- **WHEN** Claude Code runs the wrapper with a session payload on stdin
- **THEN** the user's command runs with the host's own shell invocation, working directory, environment and exact stdin bytes, and the wrapper's stdout, stderr, exit status and signal termination equal the command's, also when the payload is invalid or oversized or the log cannot be written
- **AND** a cancellation of the wrapper reaches the command's process group, logging the reading delays completion by at most 20 ms after the command exits (or after the wrapper starts, with no user command) and never waits on another session, a reading not logged within that bound is dropped, and with no user command the wrapper prints nothing and exits 0

#### Scenario: Readings from several sessions

- **WHEN** sessions report `rate_limits` windows in any order, including concurrently
- **THEN** each update appends one compact JSON line containing `seen_at` and the payload's `session_id`, `cwd`, `rate_limits` and `context_window` to `claude-statusline-<UTC YYYY-MM-DD>.jsonl` in ateam's user cache directory, which no writer reads, rewrites or locks, and the Claude reader joins valid lines from those files, keeping, for each window, the figure with the later `resets_at`, or with equal `resets_at` the higher `used_percentage`, with the time it was first seen, whatever the order of the lines
- **AND** a session repeating an older figure changes neither the kept figure nor its time, and a damaged or invalid line is skipped, never read as `0`
- **AND** each session's latest `context_window` snapshot is kept as reported, nulls included, and log files older than eight days are deleted; the snapshot is not presented as cumulative usage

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
- **AND** `claude` is `unknown` when no unexpired status line reading is logged, and `gemini` is always `unknown`

#### Scenario: Claude Code reading from the status line log

- **WHEN** the status line wrapper has logged at least one `rate_limits` window whose `resets_at` has not passed
- **THEN** `claude` is `ok`, labelled `documented`, with each unexpired window named as Claude Code names it, carrying `used_percent` and reset time, and `read_at` the oldest time a shown figure was first seen
