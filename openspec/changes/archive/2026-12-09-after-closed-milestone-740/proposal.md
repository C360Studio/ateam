# Proposal: after-closed-milestone-740
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:6e2fc6f96197

## Track

`quick`: no design trigger applies. The change modifies one existing `harness` Requirement (*Queue health checks*) and adds none, touches one capability and no gate file, adds no exported surface reachable from an adopting repository, and is off every boot and durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A closed milestone satisfies an `After:` line naming it** (recommended (a), the judge's ruling on #740). `ateam state queue-check` stops reporting Q7 for a milestone whose `After:` names a closed milestone, matched case-insensitively as today, so closing a milestone no longer turns the next one's `After:` line into a finding. Q7 still reports a title that matches no milestone, open or closed (a typo, a renamed or deleted milestone). Nobody has to edit the successor's description when a milestone closes; a satisfied line stays as history. Option (b): keep Q7 as is and have the release or close step remove the successor's `After:` line, which leaves the finding for every adopter who closes milestones by hand.
- **Closed titles come from the same milestone read, now over every state** (recommended (a)). The one listing each sync already makes asks for `state=all` instead of `state=open` on GitHub and Gitea and keeps each milestone's state. Open milestones feed Q5, Q6 and `ateam state next` exactly as today; closed ones only answer Q7's "does this title exist". A failed or partial read still makes the whole milestone check unavailable, never a finding. A repository with a long milestone history reads more pages (one per 100 on GitHub, per page size on Gitea). Option (b): a second, closed-only listing call; same data, one more request every sync.

## Why

#740: every time a milestone closes, Q7 reports the next milestone's `After:` line as dangling (v0.5.0, then v0.6.0). `internal/state/queuecheck.go:271` matches `After:` only against open milestones, so a finished prerequisite and a typo look the same.

## What Changes

1. `internal/state/queuecheck.go`: GitHub and Gitea milestone reads ask for every state and return it; the snapshot keeps open milestones in `Items` and closed titles beside them; Q7 matches both.
2. `internal/state/queuecheck_test.go`: Q7 rows for an open match, a closed match, a closed match in another case and a missing title; GitHub and Gitea read tests for the new state, paging and failure.
3. The spec delta below.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** Q5, Q6, `ateam state next` and the board keep reading open milestones only. No release or close automation, no setting, no history feature. A cache written before this change has no closed titles and reports Q7 as today until the next sync.

## Definition of Done

- An `After:` line naming a closed milestone gives no Q7; one naming no milestone at all still does, quoting the title. Literal-expectation tests for each, mutation `detection` on the Q7 match and on the state split.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
