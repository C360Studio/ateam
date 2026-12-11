# Proposal: judge-convergence-783
Approved-by:
Judged-by: codex (gpt-6.2-astra, medium) sha256:bc7981aacceb

## Track

`design`: the change edits contracts and a skill that `ateam init` ships to adopting repositories (exported surface, protocol § 2 Clarify trigger). See `design.md`. It touches no gate file.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A third rejected review is judged by neither side's model** (D1). In hold-my-beer mode, the judge comes from a provider other than the developer's and the reviewer's when one is available; otherwise it is a different model from both; when no such model is available, the coordinator stops for you. This works with one, two or three providers. Nothing new checks it in code.
- **One judged continuation per pull request** (D2). A judge rules only at the third rejected review. A fourth or later rejection stops for you, even in hold-my-beer mode, with the same three options as today.
- **The judge asks whether the disputed mechanism should exist** (D3). Like a proposal judge, it reads the rejected rounds together and can rule that the developer removes an over-built mechanism instead of patching it again.
- **The same reviewer checks the fixes** (D4). The next round goes back to the reviewer that rejected it, reviewing only what changed since, instead of a new reviewer re-reading the whole change.
- **An outside design read is the one continuation** (ruled, open question 1). The judge that orders the read also allows the next round in that ruling; the coordinator starts the read, waits for your approval of the revised proposal (or a judge's) and the developer's changes, then asks for the review. A fourth rejection comes to you.
- **ADR 0003 states the judge's and architect's provider rules** (ruled, open question 2), one clause in each role's existing row.

## Why

#783: on `C360Studio/semmachina` (19 coordinated pull requests), five pull requests took 31 of 47 rejections; the reviewer's own model judged its rejections 20 of 21 times and hold-my-beer continued up to ten rounds.

## What Changes

1. `.agents/contracts/coordinator.md`, `.agents/skills/coordinate/SKILL.md`: the judge's model rule, the fourth-rejection stop, keeping the reviewer session.
2. `.agents/contracts/judge.md`: the mechanism-cut question at the third rejection, and the continue line after an outside read.
3. `docs/model-review.md`, `docs/adr/0003-roles-and-routes.md`, `docs/daily-use.md`: one clause each.
4. `harness` Requirement *Judge approvals under the hold-my-beer opt-in*: one scenario; a bootstrap test pins the shipped text.

## Scope & Non-Goals

- **In-bounds:** the files above, their bootstrap test, this change's spec delta.
- **Non-goals:** code that picks or checks a judge; ranking a judge against the reviewer; a team setting for the cap; proposal judging; the #786 board panel.

## Definition of Done

- A bootstrap test pins the shipped sentences; a non-destructive mutation removing the fourth-rejection stop gives `detection`.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
