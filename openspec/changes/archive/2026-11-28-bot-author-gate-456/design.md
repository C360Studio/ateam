# Design: bot-author-gate-456

Drafted by claude (opus, high) in the developer run, under the design skill. Read-only on the deliverable until approval; the owner rules. Each decision is open with a recommendation.

## Context

- `internal/review/gate_github.go:283`, `gate_gitea.go:252`: `Bot` is the forge's `user.type == "Bot"` for the pull request author; GitHub Apps, Dependabot and Renovate are all typed so.
- `internal/review/gate.go:565` (main `a4f9e0a`; `:571` on PR #500): the different-agent rule is set up only when `!pull.Bot`.
- `gate.go:576` (`:590` on #500): every `implemented-by:` finding (missing, several, no agent, no model; #500 adds an agent with no group) sits inside `if !pull.Bot`.
- `gate.go:600` (`:619` on #500): `strength` runs only when `!pull.Bot`, so no strength line is printed for a bot.
- Origin: `e37563b` (`scripts/merge-check.sh`, 2026-10-20) wrote "implemented-by: … (not read for a bot's)" and "any of the three for a bot's"; `bd63686` (#82) carried `!Bot` onto strength. No spec says so: `openspec/specs/harness/spec.md:520,530` require the line on every non-draft code pull request, and `docs/model-review.md` has no bot rule.
- `internal/review/gate_test.go:634` (`bot author`): bot, no `implemented-by:`, `reviewed-by: codex (gpt-6)`, no policy, exit 0.
- PR #500 (#455, approved, not merged) rewrites the lines around all three sites but keeps each `!pull.Bot`; its design names this exemption as #456's scope. This branch merges `main` after #500 lands and before review.

## Goals / Non-Goals

**Goals:** a bot-authored pull request whose description names an implementing run gets every check a person's does; the one remaining exemption is written in the spec and visible in the output.
**Non-Goals:** telling an agent's app token from a dependency bot; #455's group reading; the dormant check path.

## Decisions

### D1. What a bot author is excused from

- **A (recommended): only from carrying an `implemented-by:` line.** A line that is there is read as for any author: format findings, strength, `cross_provider`. One condition replaces three: `checkImpl := !pull.Bot || len(impl) > 0`. Cost: none for a dependency bot, which writes no line; a bot pull request whose line is malformed now fails until it is fixed.
- **B: no exemption; every code pull request carries the line.** Closes the omission route too, but a Dependabot or Renovate pull request must name an agent that did not write it, or cannot merge. Forecloses honest attribution for non-agent bots.
- **C: keep the exemption as is and write it into the spec.** No code change; an agent on an app token keeps choosing its reviewer's strength. Forecloses nothing, fixes nothing.
- *Adopter seam:* a person's pull request is unchanged. A bot pull request that names an implementer is now judged like one; one that names none merges as today.

### D2. Saying that the strength check did not run

- **A (recommended): under a policy, a bot pull request with no `implemented-by:` line prints `strength: skipped: pull request by a bot names no implemented-by: line, so no implementer run is compared`.** A note, not a finding; it changes no exit code.
- **B: print nothing, as today.** A skipped check reads like a passed one in the job log.
- *Adopter seam:* one more output line on such pull requests; nothing parses it.

### D3. Spec shape

- **A (recommended): ADDED Requirement *Bot-authored pull requests* in `model-review`.** #457 and #467 also edit the merge gate; an ADDED block cannot drop their scenarios on archive.
- **B: MODIFIED *Merge gate and CI workflow enforcement* (`harness/spec.md:509`).** One home, but a delta of a long Requirement each sibling must rebuild after every merge.

## Risks / Trade-offs

- An agent on an app token can still omit the `implemented-by:` line and skip strength; D2 makes that visible in the log, and the reviewer contract still requires the line. Closing it needs the gate to tell an agent's bot from a dependency bot, such as a policy list of exempt logins: new gate-file surface, not built here.
- Gate-file PR: `Gate files` stays red until the owner's approval on the final head, asked last.
- Merging `main` after #500 conflicts at all three sites; the resolution keeps #500's lines and swaps `!pull.Bot` for `checkImpl`.

## Migration Plan

None. The merge check runs from the base commit, so this PR is judged by the old rule. No bot-authored pull request is open: `gh pr list --state open` on 2026-11-28 shows #493, #494 and #500, each with `is_bot: false`.

## Open Questions

None for the owner beyond approving D1–D3 (approving accepts the recommended options unless you name another).
