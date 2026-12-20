## MODIFIED Requirements

### Requirement: Coordinator host capacity

The shipped `coordinate` skill SHALL, before starting any developer, judge or reviewer run, close finished helpers, then check live sessions against a session cap, live reviewers against a lower reviewer cap, free disk against a floor, and the run's service for a spent usage limit. It SHALL hold, not drop, a launch at a limit, keep a slot for a judge or reviewer, name a capacity deadlock, and never stop a running session or close a developer session before its `closed` handoff.

#### Scenario: A launch at a limit is held and named

- **WHEN** the coordinator would start a run while its live sessions are at the cap, or a reviewer while its live reviewers are at the reviewer cap, or while free disk is under the floor
- **THEN** the shipped skill holds that launch, names it and the limit it met in the next owner message, retries it at the next wake-up, and stops no running session

#### Scenario: One snapshot, helpers before developers

- **WHEN** the coordinator checks capacity under the herdr app
- **THEN** the shipped skill reads one `hc ls --json` snapshot, keeps the entries whose `parent` is the coordinator, and counts them by name (`dev-`, `judge-` and `review-pr-`), since that JSON carries no labels
- **AND** it closes eligible finished helpers first, starts held helpers that started units wait on before any developer, and starts a developer only while one slot under the session cap stays free for a judge or reviewer

#### Scenario: All developers waiting is a named capacity deadlock

- **WHEN** every counted live session is a developer waiting on a judge, a reviewer or the owner and the helper it needs is held at the session cap, or the session cap is below 2
- **THEN** the shipped skill names a capacity deadlock in the owner message with the actions that clear it (raise the cap on that machine, or end a session), stops retrying that launch until the owner answers or a session ends, and stops no session itself

#### Scenario: Overrides are per machine and validated

- **WHEN** `ATEAM_MAX_SESSIONS`, `ATEAM_MAX_REVIEWERS` or `ATEAM_MIN_FREE_GIB` is set in the coordinator's environment
- **THEN** the shipped skill uses it only when it is a whole number of at least 1, and otherwise the machine-derived default (sessions: CPU cores; reviewers: a quarter of the cores, at least one; floor: 10 GiB, a heuristic), and no committed file sets these limits

#### Scenario: Finished helpers are closed

- **WHEN** a judge's ruling has been posted, its wake-up has arrived and its terminal is idle, or a reviewer meets the same three conditions and its latest record approves, its pull request is closed, or it declined further rounds
- **THEN** the shipped skill ends and removes that terminal

#### Scenario: A developer is closed only after its closed handoff

- **WHEN** a developer run has handed off `closed`, its wake-up has arrived and its terminal is idle
- **THEN** the shipped skill ends and removes that terminal, and never ends or removes a developer session that has not handed off `closed`

#### Scenario: A reviewer that requested changes reviews the fixes

- **WHEN** a reviewer posts `Verdict: REQUEST CHANGES`, its wake-up arrives and its terminal goes idle, and the developer then fixes the findings and hands off `ready`
- **THEN** the shipped skill has kept that reviewer's terminal open, counting it toward both caps, and sends the next round to the same session through the `ateam review request --reviewer-session` line

#### Scenario: A spent usage limit holds the launch

- **WHEN** `ateam usage --json` gives, for the service a run would use, a window with `used_percent` of at least 100 or `remaining_fraction` 0, a `resets_at` still ahead and a host `read_at` at most 24 hours old
- **THEN** the shipped skill holds that launch, or that round for a reviewer kept open, names it with the limit and its reset time in the next owner message, adds nothing to `owner-prompts:`, and starts it when the owner says to start it anyway
- **AND** when no run is in flight to wake the coordinator, that message asks the owner to message it after the reset

#### Scenario: Only a window the run would spend counts

- **WHEN** Antigravity's report, which covers Gemini models only, gives a spent window
- **THEN** the shipped skill holds a Gemini run through Antigravity and does not hold a run on another model through it, which has no reading
- **AND** for a Claude Code or Codex run every window of that service counts

#### Scenario: The reviewer checked is the one the request would use

- **WHEN** the coordinator is about to request a review
- **THEN** the shipped skill previews the same request with `--dry-run`, and checks the provider and model in the retained reviewer's latest review record when the preview says `same-session`, or the selected fresh route when it is a fresh launch
- **AND** it checks again before a separate `--fresh` fallback
- **AND** a retained reviewer whose limit is spent is held while the fresh candidate has room, and one with room is not held while the fresh candidate's limit is spent

#### Scenario: An uncertain reading never holds a launch

- **WHEN** the run's service is `unknown` or not in the report, the command fails, the reading is more than 24 hours old, the window is `disabled`, has no figure, or has no `resets_at` or one that has passed, or no window group can be matched to the run's model
- **THEN** the shipped skill does not hold the launch for usage

#### Scenario: Usage and milestones in the owner message

- **WHEN** the coordinator sends an owner message
- **THEN** the shipped skill has it paste, unchanged and in a code block, the text output of `ateam usage` and the milestone lines of `ateam state next`

### Requirement: Subscription usage readings

The usage report, which `ateam usage` reads, SHALL list the hosts `claude`, `codex` and `antigravity`, in that order, each either `ok` with its windows exactly as the host reported them (for `antigravity`, those of its group `Gemini Models` only) and the time of the reading, or `unknown` with a reason and no figure. A missing, unreadable or unparseable source, or a figure outside its range, SHALL yield `unknown`, never `0`.

#### Scenario: Antigravity reading

- **WHEN** `agy usage --json` exits 0 with a group named `Gemini Models` whose buckets, none carrying `disabled` true, each carry `window`, `remaining_fraction` between 0 and 1 and either a valid `reset_time` or none
- **THEN** `antigravity` is `ok`, labelled `documented`, with one window per bucket of that group carrying its group, window, remaining fraction and reset time, and `read_at` the time the command returned
- **AND** a bucket without a `reset_time`, or with one at the Unix epoch, keeps its fraction and has no reset time
- **AND** no window comes from any other group, and nothing in another group's buckets changes the reading

#### Scenario: Antigravity disabled limit

- **WHEN** a bucket of the group `Gemini Models` in `agy usage --json` output carries `disabled` true, a `window`, a `remaining_fraction` between 0 and 1 and either no `reset_time` or a valid one, and every other bucket of that group is valid
- **THEN** `antigravity` is `ok`, that bucket's window carries its group, window and `disabled` true with no figure and no reset time, and every other bucket of that group is read as in *Antigravity reading*
- **AND** a bucket of that group, disabled or not, whose `remaining_fraction` is missing or outside 0–1 or whose supplied `reset_time` is malformed makes `antigravity` `unknown` with its reason

#### Scenario: Codex reading from the latest usage event

- **WHEN** the `rollout-*.jsonl` files under `$CODEX_HOME/sessions` (default `~/.codex/sessions`) hold `token_count` events with non-null `rate_limits`
- **THEN** the event with the greatest timestamp across all files is selected, ties going to the greater relative file path and then the later line, whatever the walk order, where no file holds an event later than its modification time
- **AND** `codex` is `ok`, labelled `observed format`, with its primary and present secondary windows carrying `used_percent` as given (above 100 kept), `window_minutes` and reset time, its plan type, and `read_at` the event's own timestamp
- **AND** when that selected event is malformed, `codex` is `unknown`, never an older reading
- **AND** no other content of the file appears in the report, and ateam makes no network call and reads no credential of its own to obtain any reading

#### Scenario: Codex logs that cannot hold the latest event

- **WHEN** a usage event has been found and every `rollout-*.jsonl` file not yet read was last modified more than 2 seconds before that event's timestamp
- **THEN** those files are not opened, so damage in them does not change the reading, and no result kept from an earlier read is needed
- **AND** a file modified later than that is read even when its own usage events are older, and when no file holds a usage event every file is read before `codex` is `unknown`

#### Scenario: Unknown readings

- **WHEN** `agy` is absent, fails, exceeds 10 seconds or prints output that does not parse, or a Codex log that could hold the latest event cannot be read or has an unreadable usage timestamp, or no Codex usage event exists, or an Antigravity fraction is outside 0–1 or a Codex percent is negative, missing or not a number
- **THEN** that host is `unknown` with a reason and carries no window, figure or `read_at`
- **AND** `antigravity` is `unknown` in the same way when the output has no `Gemini Models` group, or that group has no bucket
- **AND** `claude` is `unknown` when no unexpired status line reading is logged

#### Scenario: Claude Code reading from the status line log

- **WHEN** the status line wrapper has logged at least one `rate_limits` window whose `resets_at` has not passed
- **THEN** `claude` is `ok`, labelled `documented`, with each unexpired window named as Claude Code names it, carrying `used_percent` and reset time, and `read_at` the oldest time a shown figure was first seen
