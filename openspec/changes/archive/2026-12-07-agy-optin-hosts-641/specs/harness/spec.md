## MODIFIED Requirements

### Requirement: Optional coordinator role

`ateam init` SHALL write a coordinator contract and a canonical `coordinate` skill. The coordinator SHALL route milestone work from `ateam state next` through developer and reviewer runs, and SHALL stop at every owner gate. It SHALL never fill `Approved-by:`, apply `gate-change-approved`, write `reviewed-by:`, or change labels or milestones.

#### Scenario: Init writes the coordinator files

- **WHEN** `ateam init` runs in an empty directory
- **THEN** it writes `.agents/contracts/coordinator.md`, `.agents/skills/coordinate/SKILL.md`, `.claude/skills/coordinate/SKILL.md` and `.gemini/commands/coordinate.toml`, and `ateam doctor --check` applies the canonical-skill checks to `coordinate`

#### Scenario: Owner gates are batched and counted

- **WHEN** a coordinated pull request reaches an owner gate
- **THEN** the coordinator stops that unit, puts the question in one message with every other pending owner question, and the pull request body's `owner-prompts:` line counts each message that first asked about it
- **AND WHEN** a later message repeats a gate already asked and still unanswered, that pull request's `owner-prompts:` line is unchanged

#### Scenario: Review is requested only on green required checks

- **WHEN** a developer run hands off a coordinated pull request at ready-for-review
- **THEN** the shipped developer contract allows a `ready` handoff only once every required check at the pull request head other than `Merge check` has passed, and the shipped `coordinate` skill reads those checks before `ateam review request`
- **AND** on a pull request touching a gate file, `Gate files` is excused as well while it waits for the owner's approval, which the developer asks for last; no other check is excused, and the pull request still merges only once `Gate files` passes at its head
- **AND** the shipped developer contract names the wait for a running check as `gh pr checks <n> --watch --required` (on Gitea, the head statuses branch protection requires), counts a required check missing from its output as not passed, and says not to wait on every check, since ateam's `ateam/*` statuses can stay `pending` past the `ready` handoff
- **AND WHEN** any other of them failed or is still running, the coordinator messages the developer run instead of requesting review

#### Scenario: Developer handoffs surface what the owner must see

- **WHEN** a developer run hands off or rewrites its pull request body
- **THEN** the shipped developer contract puts owner-owed actions in the handoff Goal, names the track with the reason for `quick`, states a gate-file claim only as the line `scripts/gate-files.sh` printed or, in a repository without that script, as its absence at the commit named, and keeps any `owner-prompts:` line unchanged
- **AND** the shipped protocol defines a gate file as a path the repository's `scripts/gate-files.sh` matches, behind a required `Gate files` check, so a repository without that script has no gate files, no `Gate files` check to wait on and no `gate-change-approved` to ask for
- **AND** the shipped `coordinate` skill's owner message lists those owed actions and repeats each proposal's track

#### Scenario: Wake-up reasons cover every developer signal

- **WHEN** the shipped `coordinate` skill starts a developer run
- **THEN** its launch prompt sends the wake-up line once the draft PR is open and after every handoff, with the reason `claimed`, `ready`, `blocked`, `question`, `holding` or `closed`, and the shipped developer contract sends a design-track proposal's open questions as `question` naming the `design.md` section
- **AND WHEN** a wake-up arrives for a handoff the coordinator has already read, the skill has it acknowledge the wake-up and do nothing else
- **AND** the launch prompt carries the wake-up as a literal command: a manifest's `[notify]` command with the coordinator's own id for `{return_to}` and the message as its last argument, or its tool text
- **AND** the shipped developer contract counts a send the host accepted as accepted, not as read; when the host refuses it because the coordinator is blocked, or the coordinator is gone, or the send failed any other way, the run neither resends nor forces it

#### Scenario: Missed wake-ups are reconciled from handoffs

- **WHEN** the owner answers the coordinator, or the host reports that a run the coordinator started blocked, errored or exited
- **THEN** the shipped `coordinate` skill runs `ateam state sync` and reads every in-flight handoff newer than its last read, reading that run's terminal when the host reported it, and queues no timed fallback wake-up

#### Scenario: Coordinator launches under the herdr app outlive the coordinator and are findable

- **WHEN** the shipped `coordinate` skill starts a developer or judge run under the herdr app
- **THEN** it starts it with `hc run --bg --json --outlive-parent`, a `--name` unique to the launch (`dev-<n>-<S>` or `judge-<n>-<S>`, `<S>` the launch's unix seconds), `--label role=developer` or `role=judge` and `--label issue=<n>`
- **AND** it passes the model and effort flags `herdr.toml` `[launch]` gives that agent's reviewer, with the prompt last, then reads the terminal to confirm the task arrived; the run outlives the coordinator while staying its child
- **AND** a developer run starts without `env ATEAM_ROLE=review`, a judge run starts with it so its hooks take no writer lease, and a proposal judge starts with `--cwd` the developer's worktree, which its prompt also names
- **AND** a claude run gets no permission flag, and the shipped developer contract hands off as `blocked` an action its host refuses, never retrying it

#### Scenario: Unattended agy runs need the owner's per-machine opt-in

- **WHEN** the shipped `coordinate` skill would start an agy developer or judge on any host, the herdr app and Enjoy included
- **THEN** it starts it only while the coordinator's environment sets `ATEAM_AGY_UNATTENDED=1`: under the herdr app with `agy --dangerously-skip-permissions --model M --effort E -i '<prompt>'` and no sandbox, on another host with that host's launch tool
- **AND** otherwise it puts the prompt in the owner message for the owner to start, says the opt-in is unset and names the adoption guide section, and starts no other agent in agy's place
- **AND** the coordinator never answers agy's folder-trust dialog, and `docs/adoption.md` states that the opt-in grants the owner's full user rights with no sandbox and that the dialog needs one answer per directory agy starts in
- **AND** `docs/adoption.md` states that the variable must be in the environment the host started the coordinator with, so a shell profile edited after the herdr core started changes nothing until `hc server restart --fresh` runs from a terminal outside herdr

#### Scenario: Proposal approvals offer only working routes and are not re-asked

- **WHEN** the shipped `coordinate` skill asks the owner to approve a proposal
- **THEN** the message gives the developer run's conversation link, or under the herdr app its terminal name as `hc attach <name>` and as the terminal to select in the app, before the pull request and offers approval through the coordinator, in that developer conversation, or by the owner's own commit, leaving out a route the developer reported its host refused
- **AND** before sending, the skill syncs and reads the branch and pull request, and drops a gate already answered
- **AND** the shipped developer contract writes `Approved-by:` only on the owner's own words, quoting them in the commit, and hands off as `blocked` when its host refuses the edit
- **AND** the coordinator passes an approval on only when the owner's own words name that proposal's digest, and never adds a digest itself

#### Scenario: Gate-file approvals and refused auto-merge arms go to the developer run

- **WHEN** a coordinated pull request waits on the owner's gate-file approval
- **THEN** the shipped `coordinate` skill's owner message names the developer run's conversation or terminal as the only place for the owner's yes
- **AND WHEN** a developer run's host refuses arming auto-merge, the shipped developer contract hands off as `blocked` naming the refusal, and the skill offers the owner confirming in that run or arming it themselves

#### Scenario: Unattended reviewers post with the forge CLI

- **WHEN** a reviewer runs the shipped `review-pr` skill
- **THEN** the skill posts the record with `gh` (on Gitea, `tea` or the API), not a connector tool an unattended run cannot approve
