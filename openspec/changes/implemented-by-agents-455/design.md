# Design: implemented-by-agents-455

Drafted by claude (opus, high) in the developer run, under the design skill. Read-only on the deliverable until approval; the owner rules. Each decision is open with a recommendation.

## Context

- `internal/review/gate.go:836`: ``gateRunsRe = ^[ \t]*`?(claude|codex|gemini)`?[ \t]*\(([^)]*)\)``, anchored, so `gateRuns` (`:884-905`) reads only the first group and splits it into `agent:model:effort` runs.
- `gate.go:538`: `iagents` is every agent name anywhere on the first `implemented-by:` line (`gateAgents`, `:871-881`), joined; `"claude codex"` for the #455 line.
- `gate.go:563-574`: `implSingle` is set only when `iagents` is exactly one agent, so for `"claude codex"` it stays empty and `:595` (`implSingle != "" && ragents == implSingle`) never fires: `cross_provider` is skipped. A prose mention (`claude (opus, high) with codex`) skips it the same way.
- `gate.go:611-618` (`strength`): implementer runs come from `gateRuns`, so codex's run never reaches `Compare` (`compare.go:28`), which compares the reviewer with each run it is given.
- `gate.go:233-256` (`Implementers`): the same `gateRuns` call; `cmd/ateam/reviewlaunch.go:197` feeds it to `EligibleReviewers` (`compare.go:189` excludes every implementer's provider under `cross_provider`) and `chooseReviewer` (`reviewlaunch.go:393-397` rejects a reviewer sharing any implementer's provider). Both are already correct for every run they get.
- Other `gateRuns` callers: `recordcomment.go:68` takes `runs[0]` of a `reviewed-by:` line; `aiprecord.go:57` needs `len(runs) == 1` for a record's `Reviewer` field.
- `internal/review/record.go:104` (dormant `ateam review check`): already rejects a reviewer sharing any implementer's provider.
- `docs/model-review.md:3`: "the reviewer must be a different agent from every implementer"; `openspec/specs/harness/spec.md:526` allows several model, effort pairs on the line (`claude (sonnet, medium, opus, high)`) and says nothing on several agents.
- `internal/bootstrap/mergecheck_test.go:532-543`: the same-agent cases name one agent; `:515-517` pin that the model is the group directly after the first agent.
- Reproduced at `edff61e`: a `-overlay` copy of `mergecheck_test.go` running the #455 body under `tiersPolicyJSON(true)` exits 0 with `strength: pass`.
- `git log -S gateRunsRe`: introduced in 196465d (#156); no later change.

## Goals / Non-Goals

**Goals:** every implementing run on the line reaches the strength comparison and the different-agent rule, in the merge check and in `ateam review request`; an agent the line names cannot drop out of both silently.
**Non-Goals:** #456 (bot exemption, `gate.go:565`), #457, #467, #466; more than one `implemented-by:` line (still a finding, `gate.go:580`); the dormant check path.

## Decisions

### D1. Which groups on the line are implementing runs

- **A (recommended): the first group at the line start, as today, then every later `agent (…)` group anywhere on the line.** Each later group's agent obeys the same letter-or-digit boundary `gateAgents` uses. Extra text can only add runs, never remove one, so a stray `codex (notes)` makes the check stricter (a missing effort finding), never weaker. `recordcomment.go:68` reads `runs[0]`, unchanged; `aiprecord.go:57` now rejects a `Reviewer` field naming two groups, which today passes reading only the first.
- **B: only a comma-separated list of groups directly after the first; text after it ignored.** Tighter grammar, but a group after prose drops out, the same failure class as #455.
- *Adopter seam:* a one-agent line reads as today. A line naming two agents now compares the reviewer with both.

### D2. An agent named on the line with no group

- **A (recommended): a finding naming that agent and asking for its `(<model>, <effort>)`.** The line names who wrote commits; an unrecorded agent is an unrecorded run. Cost: prose such as `claude (opus, high), after codex's plan` fails until rewritten.
- **B: ignore it; count only grouped agents.** Prose is free, but `claude (opus, high) with codex` lets codex review code codex co-wrote.
- *Adopter seam:* the finding prints the line it wants, so the fix is one edit to the description.

### D3. The different-agent rule with several implementing agents

- **A (recommended): under `cross_provider`, the reviewer differs from every implementing agent.** Matches `docs/model-review.md:3`, `record.go:104` and `reviewlaunch.go:394`. When claude, codex and gemini all implemented, the finding says no agent is left to review; the way out is the owner turning `cross_provider` off in the policy, a gate-file change that judges later PRs, since the check reads the policy from the base commit.
- **B: apply the rule only to the first agent.** Smaller diff, but claude reviews claude's half of a claude + codex PR.
- *Adopter seam:* without `cross_provider`, nothing changes.

### D4. Spec shape

- **A (recommended): ADDED Requirement *Every implementing run on the implemented-by line* in `model-review`.** #456, #457 and #467 are expected to edit *Merge gate and CI workflow enforcement*; an ADDED block cannot drop their scenarios on archive.
- **B: MODIFIED *Merge gate and CI workflow enforcement* (`harness/spec.md:509`).** One home for the rule, but a delta of a long Requirement each sibling must rebuild after every merge.

## Risks / Trade-offs

- A PR in flight whose `implemented-by:` names a second agent in prose fails the check once this lands; the finding names the line to write.
- The parser is a grammar over free text: a fuzz property (every agent `gateAgents` names is a run's agent or a finding, and every run's agent is one `gateAgents` names) guards the pairing beyond the examples.
- Gate-file PR: `Gate files` stays red until the owner's approval on the final head, asked last.

## Migration Plan

None. Descriptions naming one agent are unaffected; the merge check runs from the base commit, so this PR is judged by the old rule.

## Open Questions

None for the owner beyond approving D1–D4 (approving accepts the recommended options unless you name another).
