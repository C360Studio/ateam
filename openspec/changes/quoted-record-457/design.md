# Design: quoted-record-457

Drafted by claude (opus, high) in the developer run, under the design skill. Read-only on the deliverable until approval; the owner rules. Each decision is open with a recommendation.

## Context

- `internal/review/gate.go:667-715` (`record`): walks every comment; one that `ParseRecordComment` rejects, or whose agent is not the reviewer, is skipped with no output (`:683-691`); the last that designates exactly one PR commit is the record; only its verdict is read (`:699`).
- `internal/review/recordcomment.go:32-77` (`ParseRecordComment`): not a record when `recordAgent` names several agents (`gate.go:920-952`) or the designated SHAs are not prefixes of one (`:37-49`). `recordAgent` matches `gateByRe` (`gate.go:837`, unanchored) on every unfenced line, quoted ones included.
- `gate.go:844`: the `Head:` designator allows `>` before it at a line start, so `> Head: <sha>` designates a commit; `gateDesignated` (`:958-978`) then finds two commits and the comment is skipped. Introduced in 196465d (#156), from the shell grammar; `git log -S` shows no later reason.
- `gate.go:1027-1036` (`recordVerdicts`): trims spaces only, so a `> Verdict:` line is already not a verdict.
- `internal/review/aiprecord.go:98` (`unfencedLines`): drops fenced lines only; callers `gate.go:921,983,1029`, `recordcomment.go:63`, and file records `aiprecord.go:26,83`.
- `ParseRecordComment` callers outside the gate: `internal/state/forge.go:317,335` (pickup's record line), `cmd/ateam/reviewlaunch.go:493` (`ateam review notify`).
- `.agents/contracts/reviewer.md:11`: "quote it in your record as dissent"; `:19`: a second designation "makes it no record", fences are ignored. Template: `internal/bootstrap/review.go:50,61`.
- `openspec/specs/harness/spec.md:711-722`: *Merge check requires an approving review verdict*, scenario *Rejecting record blocks*.
- Reproduced at `b2db9a3` with a throwaway in-package test over `runGitHub`/`runGitea` (`gate_test.go` harness): both #457 bodies exit 0 on both forges.
- Scan of the review-record comments on the last 150 GitHub PRs: no line starting `>` carries `Head`, `Reviewed` or `Verdict`.

## Goals / Non-Goals

**Goals:** a rejecting record that quotes dissent blocks with its own verdict; no comment that names the reviewer and a verdict can drop out of the check silently; pickup and notify read the same record the gate does.
**Non-Goals:** #455, #456, #467, #466; Markdown lazy quote continuation; file records.

## Decisions

### D1. Quoted lines when reading a record

- **A (recommended): a line whose first non-blank character is `>` is a quotation and is not read for the record's agent, designated commit, verdict, model or effort.** One helper (unfenced, then unquoted) replaces `unfencedLines` at `gate.go:921,983,1029` and `recordcomment.go:63`. Cost: a record that blockquotes its own `Reviewed at` loses it (none in the 150-PR scan; D2 then reports it, never passes it). Forecloses blockquote formatting of a record's own fields.
- **B: keep reading quotes; rely on D2.** No parser change, but the contract's dissent quote then always fails the check; the contract would have to say "fence the dissent" instead.
- *Adopter seam:* records without quotes read as today; pickup and notify show the quoting record instead of the older one.

### D2. A later comment that fails the record grammar

- **A (recommended): after choosing the record, any later comment whose unfenced lines, quoted or not, carry `reviewed-by:` naming the reviewer (or the review heading naming no agent or only the reviewer) and a `Verdict:` line, but that is not a record by the reviewer designating one PR commit, is a finding naming its order among the comments and why it is not one.** With no record chosen, the existing "no review record" finding stands. Catches every shape, not only the two in #457: two agents, two designations, a SHA outside the PR. Cost: a later comment quoting a record (a developer reply) blocks until fenced or a fresh record follows.
- **B: read only unquoted lines, as D1 does.** No nuisance from quoting comments, but a rejection whose own `reviewed-by:` sits in a quote is skipped and the earlier approval decides: #457 again.
- **C: detect only the two #457 shapes.** Smallest, but leaves the class open.
- *Adopter seam:* a pull request whose comments already hold such a later comment fails the check once this lands; the finding names the comment and the record to post.

### D3. Spec shape

- **A (recommended): ADDED Requirement *Quoted dissent and malformed later records* in `model-review`,** as #455 and #456 did, so no sibling rebuilds a MODIFIED delta after each merge.
- **B: MODIFIED *Merge check requires an approving review verdict* (`harness/spec.md:711`).** One home, but a second capability delta beside the siblings'.

## Risks / Trade-offs

- Free-text grammar: a fuzz property (appending quoted lines to a record never changes `ParseRecordComment`'s result) guards D1 beyond the examples; D2 is a boolean over four facts, covered by table cases.
- Composition: #455 edits `reviewLines`/`gateRuns`, #456 the `!pull.Bot` sites; this edits `record` and the record readers. Merge `main` after each lands, before review.
- Gate-file PR: `Gate files` stays red until the owner's approval on the final head, asked last.

## Migration Plan

None. The merge check runs from the base commit, so this PR is judged by the old rule.

## Open Questions

None for the owner beyond approving D1–D3 (approving accepts the recommended options unless you name another).
