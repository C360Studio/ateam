# Design: prepare-skill-564

Drafted by claude (opus, high) as the developer run on #564, following the read-only `design` skill. The owner rules.

## Context

- `.agents/skills/coordinate/SKILL.md:14` (step 1) and `.agents/contracts/coordinator.md:7`: the coordinator stops at red `main`, at `next` naming nothing, at any scope or order question (an unplaced issue included) and at `status:needs-decision` / `status:blocked`. It reports `queue-check` findings and never fixes them, and never changes labels, milestones or an `Order:` line (`coordinator.md:5`). Nothing on the other side produces that entry state.
- `docs/daily-use.md:96-103` (§ 7): the prerequisites are prose: an `Order:` line and, to launch runs, a manifest in `.agents/hosts/`.
- `openspec/specs/harness/spec.md:1413-1435` (*Shared computed next issue*), `:1742-1759` (*Milestone-scoped next issue*): `next` reads `Order:`, `After:`, `Depends on:` and the status labels; `next --milestone '<title>'` walks one milestone and says `milestone has no order` without an `Order:` line.
- `openspec/specs/harness/spec.md:1437-1455`, `internal/state/queuecheck.go:172-177`: Q1-Q6. `queuecheck.go:20`: Q5's default limit is 15 open issues per milestone, overridden by `queue.max_milestone_issues` in `.agents/ateam.json` (`docs/adoption.md:228`). Live today: v0.4.13 holds 18 and reports Q5.
- `internal/state/forge.go:942-952`: a line starting `Owner decision` or `Owner ruling` counts as a recorded decision only with a `YYYY-MM-DD` date; pickup lists them under *Recent decisions* (`internal/state/state.go:3291`). Milestone v0.4.13's description already carries `Sequence written by claude 2026-12-02 on the owner's approval.`
- `internal/state/forge.go:51-59`: the four standard labels; `cmd/ateam/main.go:617-630`: `ateam init --github` / `--gitea` seeds them.
- `internal/bootstrap/bootstrap.go:29` (`canonicalSkills`, seven), `:439-447` (`requiredSkillMarkers`), `internal/bootstrap/templates.go:395` (`canonicalSkillBodies`), `:702-709` (init writes each canonical skill and both adapters). `openspec/specs/harness/spec.md:602-609` and four docs (README.md:79, `docs/adoption.md:31`, `docs/brownfield.md:41,129`) say "seven".

## Goals / Non-Goals

**Goals:** one skill that takes a forge from nothing, or from an unprepared live queue, to the state the coordinator expects, with one owner approval and no question it could have read.
**Non-Goals:** a new `ateam` subcommand; edits to the coordinate skill or the coordinator and judge contracts (PRs #562, #563 own them); a judge path of its own; repairing `main` CI, labels or host manifests (reported, not fixed).

## Decisions

Owner rulings already given (#564, 2026-12-02): named `prepare`; writes to the forge after approval; offers the whole plan; bounded questions with a recommendation.

### D1. Shipping

- **A (recommended): an eighth canonical skill written by `ateam init`.** `prepare` joins `canonicalSkills` with a template body and doctor markers (`## 1.`, `ateam state queue-check`, `Owner decision`). Cost: one more file set in every adopting repository, and "seven" becomes "eight" in the spec and four docs.
- **B: this repository only.** Doctor lists it under `adopter_skills` and checks only its links. No template, but adopters, who start with no milestones at all, never get it.
- *Adopter seam:* inert until run; a team with its own planning ignores it, as it ignores `coordinate`.

### D2. Where the draft lives before approval

- **A (recommended): in the session, as one plan.** Milestones (title, `Order:`, `After:`), new issues (title, problem, Definition of Done, one PR each), placements of existing issues, `Depends on:` lines and label changes, each new milestone within the Q5 limit. Nothing is written before the yes. Cost: the draft does not outlive the session.
- **B: posted to the forge first** (a draft issue or comment), so a later session or a judge could read it. Adds an artifact to create and close, which #564's "no new mechanism" rules out.
- *Adopter seam:* a user who closes the session before answering loses only the draft.

### D3. Recording the approval

- **A (recommended): both levels.** Each written milestone's description gets `Sequence written by <agent> <date> on the owner's approval.`; each existing issue whose milestone, order or label changed gets one comment `Owner decision <date> (recorded by <agent> on the owner's approval): <what changed>`. New issues need none: their milestone records them. A stale `status:blocked` (Q1, Q2) or decided `status:needs-decision` (Q3) is removed only when the draft listed it.
- **B: milestone description only.** Fewer writes, but a moved issue shows no decision and pickup's *Recent decisions* stays silent.
- *Adopter seam:* the comment is the dated form `forge.go:942` already reads; a Q3 issue whose label the draft did not list stays a finding.

### D4. Verification

- **A (recommended): one end-to-end run on a throwaway GitHub repository**, `ateam-prepare-scratch` under the owner's account: greenfield to a first milestone, then a second milestone with `After:` on the now-live repository. The developer run plays the user; evidence is the `queue-check` and `next --milestone` output for each, quoted on the PR. Owed by the owner: deleting the repository (an agent token without `delete_repo` cannot). Plus an init test and a mutation of `canonicalSkills`.
- **B: shipped text only.** No scratch repository, but #564's Definition of Done (`queue-check` clean, `next` names an issue) is then unproven until first real use.
- *Adopter seam:* none; Gitea's `tea`/API v1 path is written, not run (Risks).

## Risks / Trade-offs

- The skill is prose run by a model; the end-to-end run proves one pass on GitHub, not every model or Gitea.
- A whole-plan draft for many milestones is long; the skill drafts the next milestone in full and later ones as titles and issue lists unless asked.
- Writing `Order:` by hand is the error-prone step #564 names; the skill rereads with `ateam state sync` and `next --milestone` rather than trusting its own write.

## Migration Plan

None: a new file set. Existing adopters get it on their next `ateam init` (missing files only).

## Open Questions

None that change specs or tasks. Owner rulings are needed on D1-D4 (recommended: A for all).
