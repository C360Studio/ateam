# Tasks: state-once-619

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D2, D3: replace the rule cell of these rows in `AGENTS.md` (premise: section 3, rows starting with the quoted text) and the same rows in `.agents/rules-index.md`. Gate and enforcement cells stay. Accept: `TestAgentSetupParity`, `TestGateFileListParity` and `TestRulesIndexNamesExistingTestFiles` pass, and the row counts are unchanged.
  - "A reviewer blocks only…" becomes: A reviewer blocks only on the bar in the reviewer contract (a regression, reachable silent corruption, a shown spec or contract violation, a never-cut breach, or missing required verification) and lists every other finding `Non-blocking:`; after `REQUEST CHANGES` the author posts the invariant note the developer contract requires, and later rounds follow the reviewer contract
  - "Non-trivial work's OpenSpec `proposal.md`…" becomes: Non-trivial work's OpenSpec `proposal.md` stays one page with `## Decisions you are making by approving` and an `Approved-by:` line filled only from the owner's own words at the digest `spec:queue` prints; its first task holds the proposal-approval `OPEN-Q` hold, quoted in full as today, until then (protocol § 2 step 1)
  - "A non-trivial change declares the `quick` or `design` track…" becomes: A non-trivial change declares the `quick` or `design` track at Clarify, and takes `design`, with a `design.md` drafted by the read-only `design` skill, when a trigger in protocol § 2 step 1 applies
  - "A PR touching a gate file…" becomes: A PR touching a gate file (the same parenthesised list, unchanged) fails `Gate files` until the owner's yes naming the PR and its head is posted as protocol § 4 *Gate files* says
  - "Non-draft code PRs carry `implemented-by:`…" becomes: Non-draft code PRs carry `implemented-by:` and `reviewed-by:` lines and a review record from a reviewer not weaker by tier then band, checked by `task merge:check` (protocol § 4 *The live gate*)
- [ ] 2.2 For each removed clause, record the line in the reviewer contract, developer contract or `.agents/protocol.md` that already states it. Accept: none is left unstated; any clause found unstated is kept in the row.
- [ ] 2.3 `task verify` and `ateam doctor --check` green; bytes before and after for both files and for each role's required reads recorded here. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
