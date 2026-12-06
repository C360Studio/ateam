# Tasks: state-once-619

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:811f38b6c36a, D1-D3 as recommended (PR #674 ruling comment 7463594910).

## 2. Implementation

- [x] 2.1 D2, D3: replace the rule cell of these rows in `AGENTS.md` (premise: section 3, rows starting with the quoted text) and the same rows in `.agents/rules-index.md`. Gate and enforcement cells stay. Accept: `TestAgentSetupParity`, `TestGateFileListParity` and `TestRulesIndexNamesExistingTestFiles` pass, and the row counts are unchanged.
  - "A reviewer blocks only…" becomes: A reviewer blocks only on the bar in the reviewer contract (a regression, reachable silent corruption, a shown spec or contract violation, a never-cut breach, or missing required verification) and lists every other finding `Non-blocking:`; after `REQUEST CHANGES` the author posts the invariant note the developer contract requires, and later rounds follow the reviewer contract
  - "Non-trivial work's OpenSpec `proposal.md`…" becomes: Non-trivial work's OpenSpec `proposal.md` stays one page with `## Decisions you are making by approving` and an `Approved-by:` line filled only from the owner's own words at the digest `spec:queue` prints; its first task holds the proposal-approval `OPEN-Q` hold, quoted in full as today, until then (protocol § 2 step 1)
  - "A non-trivial change declares the `quick` or `design` track…" becomes: A non-trivial change declares the `quick` or `design` track at Clarify, and takes `design`, with a `design.md` drafted by the read-only `design` skill, when a trigger in protocol § 2 step 1 applies
  - "A PR touching a gate file…" becomes: A PR touching a gate file (the same parenthesised list, unchanged) fails `Gate files` until the owner's yes naming the PR and its head is posted as protocol § 4 *Gate files* says
  - "Non-draft code PRs carry `implemented-by:`…" becomes: Non-draft code PRs carry `implemented-by:` and `reviewed-by:` lines and a review record from a reviewer not weaker by tier then band, checked by `task merge:check` (protocol § 4 *The live gate*)
- [x] 2.2 For each removed clause, record the line in the reviewer contract, developer contract or `.agents/protocol.md` that already states it. Accept: none is left unstated; any clause found unstated is kept in the row.
  Trace at `44caab0` (lines checked with `grep -nF`):
  - Reviewer bar: `reviewer.md:9` holds the five blocking grounds, the introduces/worsens/hides-or-claimed-boundary limit, `predates this change`, the already-caught exception, `Non-blocking:` and the follow-up issue. `:11` holds the `shortcut:` interim, the invariant, the whole family, the smallest correction and the sibling paths. `:13` holds second-round closure on every path the note lists, the commits since the record, and dissent. `developer.md:5` holds the invariant note before the next round.
  - Proposal approval: `protocol.md:30` holds ≤ 60 lines and its contents, the warning, the failure for a missing decisions bullet when `design.md` exists, the `Approved-by:` format and digest inputs, invalidation by a later edit, the hold from creation removed in the same edit, and stopping at the hold.
  - Design track: `protocol.md:31` holds every trigger (including `design_paths`), ≤ 120 lines, the design skill link, and one approval lifting both documents; "read-only" stays in the row.
  - Merge gate: `protocol.md:89` holds the code-PR file definition, agents with model and native effort, `cross_provider`, both record forms, clean `main` merges or docs-only commits (Gitea: no later commit), the ruleset or branch protection, and `class:flake`. `ateam review compare` is named in no owning section, so it is kept in the row.
  - Gate files: `protocol.md:95` holds the label and the `gate-change-approved: <sha>` comment, the live head and the push that resets it, `pull_request` from the PR's own tree, judging by its edited copy, the missing check on delete or rename, the claiming developer posting both, asking last, and no other agent applying the label.
- [x] 2.3 `task verify` and `ateam doctor --check` green; bytes before and after for both files and for each role's required reads recorded here. Gate files: this change will touch none.
  Evidence at `44caab0`: `task verify` exit 0 on a clean tree; `ateam doctor --check` (`go run ./cmd/ateam`) exit 0; `TestAgentSetupParity`, `TestGateFileListParity`, `TestRulesIndexNamesExistingTestFiles` and `TestAdopterWordingInGeneratedAndRepoFiles` pass within it. Bytes: `AGENTS.md` 15,747 -> 13,827 (-1,920); `.agents/rules-index.md` 12,328 -> 9,542 (-2,786); total -4,706. Required reads: every role's host loads `AGENTS.md`, so each read drops by 1,920 B; no contract or skill makes `.agents/rules-index.md` a required read. Nothing moved elsewhere: the owning sections are unchanged. Mutation: not applicable, no logic changed; the existing parity tests guard row counts and the gate-file list.

## 3. Close

- [x] 3.1 After the approving review record (codex APPROVE at `d75ffdf`, https://github.com/C360Studio/ateam/pull/674#issuecomment-7463769104): archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
