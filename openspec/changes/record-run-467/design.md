# Design: record-run-467

Drafted by claude (opus, high) in the developer run, under the design skill. Read-only on the deliverable until approval; the owner rules. Each decision is open with a recommendation.

## Context

- `internal/review/gate.go:764-773` (`gateIsDoc`): a `.md` name is a document unless under `.claude/agents/`, `.agents/contracts/` or `.agents/skills/review-pr/` (#325). `.claude/skills/review-pr/SKILL.md` (the adapter `/review-pr` loads) is a document; `.gemini/commands/review-pr.toml` is code by suffix.
- `internal/state/commitstatus.go:646-653` (`statusIsDoc`) copies `gateIsDoc` for the commit statuses.
- Wording that lists the exclusions: `.agents/protocol.md:88` (§ 4), `.agents/rules-index.md:41`, generator rows `internal/bootstrap/templates.go:714,716` (written by `ateam init`, checked by `reviewrecord.go:90-91`), `openspec/specs/harness/spec.md:526` (*Merge gate and CI workflow enforcement*, "a document only when", a necessary condition).
- `gate.go:521-606` (`reviewLines`): strength runs only `if g.findings == 0 && !pull.Bot && hasPolicy` (`:600`), reading the description's lines; returns `gateLines{reviewer}` (`:605`).
- `gate.go:667-692` (`record`): a comment is skipped when `ParseRecordComment` rejects it or `rec.Agent` is neither `""` nor the reviewer (`:684`); its `Model`/`Effort` are never read.
- `internal/review/recordcomment.go:57-75`: the run is the first `reviewed-by:` group naming the record's agent, kept only when model and effort match `recordToken`; a heading-only record (`Agent ""`) has none.
- `internal/review/compare.go:116` (`loose`): the policy's model spelling rule (case and whitespace folded).
- Reviewer contract template `internal/bootstrap/review.go:61-66`: the copy block already carries `reviewed-by: <agent> (<model>, <effort>)`; the text still allows the heading-only form.
- Scan of the last 150 merged GitHub PRs (137 with a record): every latest record names a run, and it equals the description's `reviewed-by:` run; no heading-only record.
- Test fixtures: `healthyWorld` (`gate_test.go:122`) posts `reviewed-by: codex` with no run under no policy (unaffected under D2 A); `reviewGH` (`internal/bootstrap/mergecheck_test.go:415`) copies the description's line into the record, so its policy cases already match.
- Reproduced at `064152b` with a throwaway `reviewGH` test: description `codex (gpt-6-astra, high)`, record `codex (gpt-5.4, low)`, policy set: `strength: pass`, `merge-check: ok`; a PR changing only `.claude/skills/review-pr/SKILL.md` with no record: `documents only`, `merge-check: ok`.

## Goals / Non-Goals

**Goals:** the run whose strength the gate compares is the run that wrote the record; Claude's `/review-pr` instructions need a review like their twins.
**Non-Goals:** #455, #456, #457, #466; a later record by another agent (dissent, unchanged); the dormant `ateam review check` path; pickup and notify parsing.

## Decisions

### D1. Which adapter paths are code

- **A (recommended): add the `.claude/skills/review-pr/` prefix** to `gateIsDoc` and `statusIsDoc` and to the wording above. The `.gemini` twin is already code.
- **B: every path under `.claude/skills/`.** Covers future reviewer-facing skills, but makes edits to unrelated skill adapters code pull requests.

### D2. Record run against the description's line

- **A (recommended): when the policy exists, the chosen record's run must equal the description's `reviewed-by:` run** (model by `loose`, effort case-insensitive); otherwise a finding naming both runs and the record's commit. Record choice is unchanged (latest by the reviewer designating one commit), so a mismatch never makes an older record count. Applies whenever `hasPolicy`, bot pull requests included, since that is when the line's run decides strength. Without a policy the line's model is not compared with anything and stays informational.
- **B: skip mismatching records and use the latest matching one.** Lets an older approval decide over a newer rejection by another effort: the #457 class.
- **C: compare tier and band, not spelling.** Tolerates `gpt-6-astra` vs `GPT-6 Astra`, which `loose` already folds, and lets a record by a stronger run differ from the line; equality is simpler and the reviewer writes both.

### D3. A record that names no run, under a policy

- **A (recommended): a finding**, "the record names no `reviewed-by:` run to compare"; the contract drops the heading-only form for the gate (the parser keeps reading it for pickup and notify). Otherwise a heading-only record would bypass D2.
- **B: exempt it.** Keeps the legacy form, and the bypass.

### D4. Spec shape

- **A (recommended): ADDED Requirement *Review record run and the Claude review-pr adapter* in `model-review`**, as #455–#457 did; the harness Requirement's "document only when" stays true (a necessary condition), and #466 is about to edit it.
- **B: MODIFIED *Merge gate and CI workflow enforcement*.** One home, but a >500-character MODIFIED body (strict check after archive) racing #466.

## Risks / Trade-offs

- Composition: #457 also edits `record` (a finding for a later malformed record) and the record readers (quoted lines). This finding sits after record choice and reads `ParseRecordComment`'s run, so a quoted `> reviewed-by:` never supplies it. Merge `main` after #455, #456 and #457 land, before review.
- An adopter with a policy whose reviewers post bare `reviewed-by: codex` records fails once its base carries this; the finding names the line to write. The merge check runs from the base, so this PR is judged by the old rule.
- Gate-file PR: `Gate files` stays red until the owner's approval on the final head, asked last.

## Migration Plan

None beyond the contract text; `ateam init` regenerates the rows.

## Open Questions

None for the owner beyond approving D1–D4 (approving accepts the recommended options unless you name another).
