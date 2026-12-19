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

- **WHEN** Antigravity reports its `Claude and GPT models` weekly window spent and its `Gemini Models` windows with room
- **THEN** the shipped skill holds an Antigravity run on a Claude or GPT model and does not hold one on a Gemini model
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

### Requirement: Usage command

`ateam usage` SHALL read the same report as `GET /api/usage` and print one line per usage window with its host, window name, a 20-cell plain-text bar, the percent used and the local reset date and time; `--json` SHALL print the report itself, unchanged. A missing value SHALL print `unknown` with its reason, never a number. A service not installed SHALL have no line. It SHALL exit 0 whether or not a host is `unknown`, and 2 with usage on an argument it does not define, before any read.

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

#### Scenario: A service that is not installed

- **WHEN** a host is `unknown`, its command (`claude`, `codex` or `agy`) is not on `PATH`, and its folder (`$CLAUDE_CONFIG_DIR` or `~/.claude`; `$CODEX_HOME` or `~/.codex`; `~/.gemini/antigravity-cli`) does not exist
- **THEN** the text has no line for it, while `--json` lists it as `unknown` with its reason, in the same shape as any other host
- **AND** a host with its command, its folder or a reading keeps its lines, `unknown` with its reason included
- **AND** when none of the three is installed the text is the one line `no service found: Claude Code, Codex and Antigravity are not installed`, with exit 0
