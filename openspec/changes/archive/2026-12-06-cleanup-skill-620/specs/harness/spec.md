## ADDED Requirements

### Requirement: Clean-up skill

`ateam init` SHALL write a canonical `cleanup` skill with Claude and Gemini adapters. The skill SHALL remove only by running verbatim the `approve:` line of an `ateam state prune --dry-run` preview the owner approved with one yes, SHALL print a refused command for the owner instead of retrying it, SHALL record each candidate's lease and handoff before removal, and SHALL call a session ended only for a `stale` lease with reason `pid exited`, closing none.

#### Scenario: Init writes the clean-up skill

- **WHEN** `ateam init` runs in an empty directory
- **THEN** it writes `.agents/skills/cleanup/SKILL.md`, `.claude/skills/cleanup/SKILL.md` and `.gemini/commands/cleanup.toml`, the skill byte-equal to this repository's copy, and `ateam doctor --check` applies the canonical-skill checks to `cleanup`

#### Scenario: The shipped skill removes only through an approved bounded prune

- **WHEN** `ateam init` writes `.agents/skills/cleanup/SKILL.md`
- **THEN** it names `ateam state prune --dry-run`, the `approve:` line, `ateam state writer --json` before removal and `unverified`, and `ateam doctor --check` fails once `ateam state prune --dry-run` or `ateam state writer --json` is removed from it

## MODIFIED Requirements

### Requirement: Prune finished worktrees the caller owns

`ateam state prune [--dry-run] [--agent <name>] [--force] [--only <name>@<head>]...` SHALL remove a linked worktree and its branches only when the caller's agent owns it, it is clean and labelled finished, any other session's lease reads `stale` with reason `pid exited`, no other session occupies it, and any `--only` names it at its head. It SHALL list every other linked worktree with its keep reason, warn when forge sync fell back to the cache, and mark prune candidates in pickup.

#### Scenario: A finished, clean, owned worktree is removed

- **WHEN** `claude` runs `ateam state prune` and a linked worktree on `claude/<topic>` is clean and labelled `merged via #<n>` or `merged (ancestor of main)`
- **THEN** the worktree is removed only if its live branch and head still match the refreshed state, the local branch is deleted only while it points at that head, the remote branch is deleted only under a lease on that head (`--force-with-lease`), and one `removed <branch>: <label>` line is printed
- **AND** a worktree whose head or branch moved since the refresh is kept as `moved since refresh`, a local or remote branch that moved before its deletion is kept and named, and a branch deletion that fails without the branch having moved is reported as `failed` with git's error

#### Scenario: Unsafe or foreign worktrees are kept

- **WHEN** a linked worktree is dirty, has an unknown dirty state, is labelled `ahead of merged`, `open PR`, `no PR`, `PR unknown (cache predates branch)`, or `no commits yet`, is on another agent's prefix or no agent prefix, is the current checkout, or is on the default branch
- **THEN** it is listed as `kept <branch>: <reason>` and nothing about it changes
- **AND** a worktree on a branch with no agent prefix is kept as `no agent prefix (host-created branch)`
- **AND** the main working tree (the first `git worktree list` entry) is kept as `main working tree`, whatever its branch

#### Scenario: A detached review checkout of a closed PR is removed

- **WHEN** a detached linked worktree's directory is named `<agent>-review-pr-<n>[-<suffix>]` for the caller's agent, no cached PR `<n>` on any forge is open, and its head equals the head of a closed or merged cached PR `<n>`
- **THEN** the checkout is pinned to a temporary branch, removed, and the pin deleted only while it still points at that head, so a commit landing during removal stays on the pin
- **AND** if any cached PR `<n>` is open, or no closed PR `<n>` has that head, the worktree is kept
- **AND** with or without `--force`, a checkout is kept under the same lease and handoff rules as a finished branch worktree

#### Scenario: Dry run and pickup hint

- **WHEN** `--dry-run` is passed
- **THEN** the same lines are printed with `would remove` in place of `removed`, and no worktree, branch, or remote ref changes
- **AND** when any line reads `would remove`, a last line `approve: ateam state prune --agent '<agent>' [--force] --only '<name>@<head>' ...` names each of them with its full head sha, `--force` only when it was passed; after the `approve: ` label it is one POSIX shell command whose `--agent` and `--only` arguments are single-quoted (an embedded `'` written `'\''`), so a branch name's `$`, backticks, quotes or command separators reach `ateam` as literal text
- **AND WHEN** pickup renders a worktree the same check would remove for the current agent, its line ends with `, prune candidate)`

#### Scenario: A finished worktree another session occupies is kept

- **WHEN** a finished, clean, owned worktree (a branch, coordinator or detached review checkout) has a `.ateam/writer.json` from a session other than the caller's
- **THEN** with or without `--force` it is removable only when `ateam state writer` classifies that lease `stale` with reason `pid exited`, and any other lease keeps it as `lease <state> (<reason>); session unverified`: `stale` with reason `past ttl` (other host, other PID namespace or no recorded host), `live` or `unknown`
- **AND** an unreadable lease or `.ateam/state.json` keeps it as `writer lease unreadable: <err>` or `handoff cache unreadable: <err>`, with or without `--force`, while a missing lease file or cache keeps nothing
- **AND** without `--force`, a `pid exited` lease seen within the writer-lease TTL, or a handoff for its branch from another session written less than 30 minutes ago, keeps it as `session <id> holds the lease (<age> ago)` or `session <id> handed off <age> ago; prune after 30m or pass --force`, and pickup does not mark it a prune candidate
- **AND** a lease or handoff from the caller's own session does not keep it, while with no resolvable caller session none counts as the caller's own
- **AND WHEN** `--force` is passed, only that TTL, that handoff window and the coordinator rule are lifted; a removal that needed one of them is listed as `would remove (forced)` with `--dry-run`, and every other keep reason still holds

#### Scenario: Pickup names the owner of a host-created branch

- **WHEN** pickup renders a linked worktree whose branch has no agent prefix (a host such as T3 Code created it on `t3/<topic>`)
- **THEN** its line names the agent from that worktree's handoff slot for the branch, else from its writer lease, else `owner unknown`

#### Scenario: The coordinator worktree is kept

- **WHEN** a clean linked worktree on the caller's `<agent>/coordinator` branch is labelled `merged (ancestor of main)` or `merged via #<n>`
- **THEN** without `--force` it is listed as `kept <agent>/coordinator: coordinator worktree; pass --force once the run has ended`, and pickup does not mark it a prune candidate
- **AND WHEN** `--force` is passed, the coordinator rule is lifted and it is removed under every other check of this Requirement (with `--dry-run`, listed as `would remove (forced)`): no lease file or the caller's own lease imposes no lease-based keep, any other lease permits removal only when `ateam state writer` classifies it `stale` with reason `pid exited`, and the handoff window and a proven-exited lease's TTL are lifted as for any forced worktree

#### Scenario: An Antigravity tool shell resolves the caller as agy

- **WHEN** `ateam state prune` runs with no `--agent` from a shell whose environment sets `ANTIGRAVITY_AGENT` to a non-empty value and neither `ATEAM_AGENT` nor a Claude, Codex or Gemini host variable (`CLAUDECODE`, `CLAUDE_SESSION_ID`, `CODEX_SESSION_ID`, `GEMINI_SESSION_ID`)
- **THEN** the caller is `agy`, so a finished, clean `agy/<topic>` worktree is removed (with `--dry-run`, listed as `would remove`) and a `gemini/<topic>` worktree is kept as `owned by gemini`
- **AND** when `ATEAM_AGENT` is also set, its value is the caller

#### Scenario: Removal is bounded to the approved preview

- **WHEN** `--only <name>@<head>` is passed one or more times, `<name>` as prune prints it (the branch, or the directory of a detached checkout)
- **THEN** a linked worktree no `--only` names is kept as `not in the approved preview`, even when it would otherwise be removed
- **AND** a named worktree whose head is not `<head>` is kept as `moved since preview`
- **AND** a named worktree at `<head>` is removed only if every other rule of this Requirement still allows it

### Requirement: Adopter skills and adapter aliases

`ateam doctor` SHALL apply its canonical-skill checks only to the nine skills ateam generates (`pickup`, `handoff`, `preflight`, `ponytail`, `review-pr`, `design`, `coordinate`, `prepare`, `cleanup`), and SHALL check other skills and adapters only for links that resolve.

#### Scenario: Adopter skill

- **WHEN** `.agents/skills/` holds a skill that is not one of the nine canonical skills and that no canonical adapter aliases
- **THEN** doctor requires no numbered heading, procedure markers, adapters, line cap or checkbox rule for it, and lists it under `adopter_skills` in its JSON output (an empty list when there is none)

#### Scenario: Dangling adapter link

- **WHEN** a `.claude/skills/<x>/SKILL.md` or `.gemini/commands/<x>.toml` adapter links to a path under `.agents/skills/` that is not a regular file (a link naming only a skill means its `SKILL.md`; a link starting `./` or `../` resolves from the adapter's own directory, a bare one from the repository root)
- **THEN** doctor reports a violation naming the adapter and the missing target (`<adapter>: links to missing <target>`), and does not report the link as an alias

#### Scenario: Adapter alias

- **WHEN** an adapter named `<x>` links to an existing `.agents/skills/<y>/SKILL.md` with `<y>` different from `<x>` (an adapter's skill is the one its first `.agents/skills/` link names, and a trailing `.` is not part of the name)
- **THEN** doctor lists `alias: .claude/skills/<x> -> .agents/skills/<y>` (or `alias: .gemini/commands/<x>.toml -> .agents/skills/<y>`) under `skill_aliases` in its JSON output without a violation, and when `<x>` is a canonical skill its canonical checks read `.agents/skills/<y>/SKILL.md` and also `.agents/skills/<x>/SKILL.md` (Codex and Antigravity read `.agents/skills/` directly, so the generic file is checked even when both adapters alias elsewhere), and its adapter must link to `<y>` and say "fully"

#### Scenario: Canonical adapters resolving to different skills

- **WHEN** the Claude and Gemini adapters of a canonical skill resolve to different skills, for example the Claude adapter aliases `<y>` and the Gemini adapter links to the generic `<x>`
- **THEN** doctor applies that canonical skill's checks to each resolved `SKILL.md` and to the generic `.agents/skills/<x>/SKILL.md`, and a canonical adapter that is missing or has no `.agents/skills/` link must link to the generic file as before
