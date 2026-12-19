# harness

## MODIFIED Requirements

### Requirement: Subscription usage readings

The board SHALL serve `GET /api/usage` as a protected read under the same loopback-or-token rule as other board reads. It SHALL list the hosts `claude`, `codex`, `antigravity` and `gemini`, each either `ok` with its windows exactly as the host reported them and the time of the reading, or `unknown` with a reason and no figure. A missing, unreadable or unparseable source, or a figure outside its range, SHALL yield `unknown`, never `0`.

#### Scenario: Antigravity reading

- **WHEN** `agy usage --json` exits 0 with groups of buckets, none carrying `disabled` true, each carrying `window`, `remaining_fraction` between 0 and 1 and `reset_time`
- **THEN** `antigravity` is `ok`, labelled `documented`, with one window per bucket carrying its group, window, remaining fraction and reset time, and `read_at` the time the command returned
- **AND** a `reset_time` at the Unix epoch is omitted, and a request less than 60 seconds after a reading reuses it without running the command again, and concurrent requests share one run

#### Scenario: Antigravity disabled limit

- **WHEN** a bucket in `agy usage --json` output carries `disabled` true, a `window`, a `remaining_fraction` between 0 and 1 and either no `reset_time` or a valid one, and every other bucket is valid
- **THEN** `antigravity` is `ok`, that bucket's window carries its group, window and `disabled` true with no figure and no reset time, and every other bucket is read as in *Antigravity reading*, a Unix epoch `reset_time` omitted included
- **AND** any other parse failure makes `antigravity` `unknown` with its reason: a disabled bucket whose `remaining_fraction` is missing or outside 0–1 or whose supplied `reset_time` is malformed, or a bucket without `disabled` true that has no `reset_time`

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

### Requirement: Subscription usage panel on the board

The board SHALL show a read-only Subscription usage panel from `GET /api/usage`, loaded apart from the board state and refreshed every 60 seconds while the page is visible. Per host it SHALL show the source, stability label, reading age, and per window its label, its figure as the host gave it ("left" or "used", unclamped) and its reset time. A disabled window SHALL read "disabled". Any other missing reading, figure, reset or reading time SHALL read "unknown", never 0.

#### Scenario: Readings with source, stability and age

- **WHEN** `/api/usage` reports Antigravity `ok` with a window of remaining fraction 0.62 and a reset time, and Codex `ok` with a window of used percent 120 and stability `observed format`
- **THEN** the Antigravity window reads `62% left` with its reset time, the Codex window reads `120% used` labelled `observed format`, and each host shows its source and the age of its `read_at`

#### Scenario: Unknown, never zero

- **WHEN** a host is `unknown`, or an `ok` host's window that is not `disabled` has no figure or no reset time, or the host has no `read_at`
- **THEN** the panel shows `unknown` with the host's reason, `unknown` for the figure, `reset unknown`, or `unknown age` respectively, and no `0%` appears for any missing value

#### Scenario: Disabled window

- **WHEN** `/api/usage` reports an `ok` host with one window `disabled` and others with figures
- **THEN** that window reads `disabled` with no percentage and no reset text, and the others read as before

#### Scenario: Usage request fails

- **WHEN** any `/api/usage` request fails or returns no host list
- **THEN** all four hosts show `unknown` with the request error and no figure from an earlier report remains
- **AND** the next successful request displays its report

#### Scenario: Refresh follows page visibility

- **WHEN** the panel is mounted and the page stays visible for 60 seconds
- **THEN** it requests `/api/usage` again
- **AND** while the page is hidden it makes no request, on becoming visible it requests at once, and after the panel is destroyed it makes none
