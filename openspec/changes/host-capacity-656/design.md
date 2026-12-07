# Design: host-capacity-656

Drafted in the developer run: claude, opus (`claude-opus-5-5`), medium effort.

## Context

- `.agents/skills/coordinate/SKILL.md:18` starts a developer run with the host's launch tool (herdr: `hc run --bg … --label role=developer`) and checks nothing about the host first; it already lists the coordinator's own children with `hc ls --label role=developer`.
- `SKILL.md:22` starts reviewers through `ateam review request --return-to <id> <pr>`, which prints the herdr manifest's launch text.
- `.agents/hosts/herdr.toml:31` names a reviewer terminal `review-pr-{pr}-<S>` and gives it no `role=` label; the file is a gate file (`scripts/gate-files.sh`).
- `SKILL.md:34` starts judges as `judge-<n>-<S>` with `--label role=judge`; nothing ends a judge or reviewer terminal after its comment lands (`grep -rn 'hc kill\|hc rm' .agents docs` finds none).
- `.agents/contracts/coordinator.md:5` lists the owner gates and stop conditions; it names no host limit.
- `AGENTS.md:81` and `docs/adoption.md:207`: per-machine values go in `ATEAM_*` env, not `.agents/ateam.json`; `docs/adoption.md:273` documents `ATEAM_AGY_UNATTENDED`, a skill-only env var no ateam command reads, as precedent.
- `hc ls --help`: `--label K=V` filters, `--json` output; `hc kill <t>` ends a program, `hc rm <t>` removes a finished terminal.
- Measured 2026-12-07 on the owner's Mac: `getconf _NPROCESSORS_ONLN` = 10; `df -Pk .` = 18,694,192 KiB (17.8 GiB) free; a worktree with `ui/node_modules` ≈ 71–86 MB; `go env GOCACHE` = 14 GB (25 GB before the 2026-12-06 trim).

## Goals / Non-Goals

- Goals: the coordinator never starts a run past a session cap or under a free-disk floor; held launches are named to the owner and retried; finished judge and reviewer terminals are closed.
- Non-goals: an ateam command; stopping running sessions; trimming GOCACHE; labelling reviewer launches.

## Decisions

**D1. Where the check lives (recommended: a).**
(a) Skill text: the coordinator runs `getconf _NPROCESSORS_ONLN`, `df -Pk <repository root>` and its host's session list itself. Cost: two paragraphs and a phrase test; no code. Blast radius: one shipped skill. Forecloses tested thresholds; the arithmetic is the agent's.
(b) `ateam state capacity` printing `capacity: ok` or `capacity: hold <reason>`. Cost: a command, its flags, Go tests with mutation evidence, and shelling out to `hc` for herdr-only counts. Blast radius: new CLI surface for every adopter during the feature freeze. Forecloses nothing; (a) can move to (b) later.
Adopter seam: an adopter's coordinator follows the shipped skill; doing nothing gets the defaults in D3.

**D2. What is counted (recommended: a).**
(a) Sessions and free disk. Live sessions are the coordinator's own herdr children with `role=developer` or `role=judge`, plus reviewer terminals whose name starts `review-pr-` (no label exists, and adding one touches the gate file `herdr.toml`). Disk is the `df` available column for the repository's filesystem. Cost: three `hc ls` reads and one `df`. Forecloses reacting to load spikes.
(b) Also load average and memory pressure. Cost: `uptime` parsing plus macOS-only `memory_pressure`; a reading taken between two verify runs says nothing about the next. On 2026-12-06 memory stayed 68% free.
Adopter seam: on a host without a session list (cli, Enjoy), only the disk floor applies; the skill says so.

**D3. Defaults and overrides (recommended: a).**
(a) Sessions = cores; reviewers = cores / 4 rounded down, at least 1; disk floor 10 GiB; overrides `ATEAM_MAX_SESSIONS`, `ATEAM_MAX_REVIEWERS`, `ATEAM_MIN_FREE_GIB`, a positive integer each, any other value ignored. Cost: one docs paragraph. One verify's GOCACHE growth is unmeasured; 10 GiB is over 100 worktrees of ~80 MB, and the floor is overridable.
(b) The issue's 20 GiB floor. Holds every launch on the owner's Mac today (17.8 GiB free).
Adopter seam: unset env gives the machine-derived defaults; a committed setting cannot change them (per-machine values, AGENTS.md § 3).

**D4. At a limit (recommended: a).**
(a) Hold the launch, name it and the limit in the next owner message (`#641 held: 10 of 10 sessions live`), and retry at the next wake-up; never stop a running session. A hold is not a question and adds no `owner-prompts:` count.
(b) Stop the oldest idle developer to make room. A safety action on running work; rejected by the issue.

**D5. Closing finished helpers (recommended: a).**
(a) After a judge's ruling comment or a reviewer's record is posted, its wake-up arrived and `hc ls` shows the terminal idle, `hc kill <name>` then `hc rm <name>`. Reviewer review checkouts left behind are already removed by `ateam state prune`. Developers are never closed by the coordinator.
(b) Leave closing to the owner. Today's state: 15 idle judges held ~2 GB.

## Risks / Trade-offs

- The agent does the arithmetic; a wrong count holds or over-launches by one. Mitigation: the skill gives the exact commands and the comparison.
- Closing a reviewer that has not yet removed its checkout leaves the checkout for `ateam state prune`.

## Migration Plan

None: defaults apply on the next coordinator run.

## Open Questions

None needing an owner ruling beyond each Decision's recommended option.
