# harness

## MODIFIED Requirements

### Requirement: Subscription usage readings

The board SHALL serve `GET /api/usage` as a protected read under the same loopback-or-token rule as other board reads. It SHALL list the hosts `claude`, `codex` and `antigravity`, in that order, each either `ok` with its windows exactly as the host reported them and the time of the reading, or `unknown` with a reason and no figure. A missing, unreadable or unparseable source, or a figure outside its range, SHALL yield `unknown`, never `0`.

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
- **THEN** the event with the greatest timestamp across all files is selected, ties going to the greater relative file path and then the later line, whatever the walk order, where no file holds an event later than its modification time
- **AND** `codex` is `ok`, labelled `observed format`, with its primary and present secondary windows carrying `used_percent` as given (above 100 kept), `window_minutes` and reset time, its plan type, and `read_at` the event's own timestamp
- **AND** when that selected event is malformed, `codex` is `unknown`, never an older reading
- **AND** no other content of the file appears in the response, and ateam makes no network call and reads no credential of its own to obtain any reading

#### Scenario: Codex logs that cannot hold the latest event

- **WHEN** a usage event has been found and every `rollout-*.jsonl` file not yet read was last modified more than 2 seconds before that event's timestamp
- **THEN** those files are not opened, so damage in them does not change the reading, and no result kept from an earlier read is needed
- **AND** a file modified later than that is read even when its own usage events are older, and when no file holds a usage event every file is read before `codex` is `unknown`

#### Scenario: Unknown readings

- **WHEN** `agy` is absent, fails, exceeds 10 seconds or prints output that does not parse, or a Codex log that could hold the latest event cannot be read or has an unreadable usage timestamp, or no Codex usage event exists, or an Antigravity fraction is outside 0–1 or a Codex percent is negative, missing or not a number
- **THEN** that host is `unknown` with a reason and carries no window, figure or `read_at`
- **AND** `claude` is `unknown` when no unexpired status line reading is logged

#### Scenario: Claude Code reading from the status line log

- **WHEN** the status line wrapper has logged at least one `rate_limits` window whose `resets_at` has not passed
- **THEN** `claude` is `ok`, labelled `documented`, with each unexpired window named as Claude Code names it, carrying `used_percent` and reset time, and `read_at` the oldest time a shown figure was first seen

## ADDED Requirements

### Requirement: Usage command

`ateam usage` SHALL read the same report as `GET /api/usage` and print one line per usage window with its host, window name, a 20-cell plain-text bar, the percent used and the local reset date and time; `--json` SHALL print the report itself, unchanged. A missing value SHALL print `unknown` with its reason, never a number. It SHALL exit 0 whether or not a host is `unknown`, and 2 with usage on an argument it does not define, before any read.

#### Scenario: One scale for every host

- **WHEN** Codex reports 27 percent used of a 10080-minute window and Antigravity reports a remaining fraction of 0.41 for `weekly` in group `Gemini Models`, both with a future reset time
- **THEN** the Codex line reads `weekly`, 5 of 20 cells filled, `27% used` and its reset date and time in local time
- **AND** the Antigravity line reads `Gemini Models weekly`, 12 of 20 cells filled and `59% used`, while `--json` carries `remaining_fraction` 0.41
- **AND** a used percent of 120 prints `120% used` with 20 cells filled

#### Scenario: Missing values

- **WHEN** a host is `unknown`
- **THEN** it prints one line with `unknown` and the report's reason
- **AND** a window without a figure prints `unknown (usage not reported)` with no bar or percent
- **AND** a window with a figure and no reset time prints its bar and percent with `reset unknown (time not reported)`

#### Scenario: A disabled limit

- **WHEN** a window is marked `disabled`
- **THEN** its line prints `disabled`, with no bar, percent or reset time

#### Scenario: A reset that has passed

- **WHEN** a window has a figure and its reset time is not after the current time
- **THEN** its line prints `unknown (reset passed at <local reset date and time>)` with no bar or percent, and `--json` carries the window unchanged

### Requirement: Milestone progress beside the next issue

`ateam state next` and the MCP `next` action SHALL print, after the next-issue lines, one line per open milestone in the active forge's last milestones read, with its title, the usage command's bar and `<closed> of <total> closed` from the forge's own counts. Without a usable read it SHALL print `milestones: unavailable` with the reason, never a zero count. It SHALL make no forge call of its own and change neither the named issue nor the exit code.

#### Scenario: Open milestones

- **WHEN** the last read holds open milestones A with 3 open and 1 closed issues and B with none of either
- **THEN** A's line shows 5 of 20 cells filled and `1 of 4 closed`, B's shows an empty bar and `0 of 0 closed`, and closed milestones are not listed
- **AND** the lines are the same with `--milestone`, and when no next issue is named

#### Scenario: Milestones not read

- **WHEN** the active forge has no milestones snapshot, or its last milestones read failed
- **THEN** the output reads `milestones: unavailable` with `not read` or the failure, and shows no count
- **AND** a successful read with no open milestone prints `milestones: none open`
