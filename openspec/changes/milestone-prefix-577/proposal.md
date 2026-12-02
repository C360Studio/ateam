# Proposal: milestone-prefix-577
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:301394c78493

## Track

`design`: it changes what an existing command reports and adds a non-zero exit where `ateam state next --milestone` exited 0, the same exported-surface trigger #543 took. One capability (`harness`), no new Requirement, no gate file. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **You can name a milestone by the start of its title** (D1). When the name you give is not a whole title, the next command picks the one open milestone whose title begins with it and continues with a space, so `v0.4.13` finds `v0.4.13 Review, judge and coordinator follow-ups` and `v0.4.1` does not. The start must match letter case exactly; a whole title still matches whatever its case, as today.
- **A milestone with nothing left open still counts as existing** (D2). The next command checks the name against the list of open milestones that a sync already reads, as well as against open issues. An open milestone with no open issue still says there is no open issue in it. If that list could not be read, only milestones with open issues are known, and an empty one is reported as not found.
- **A name that matches no milestone, or more than one, is an error, not an empty milestone** (D3). The command says there is no such milestone, or that the name is ambiguous and lists every title it matched, and exits with a failure. A coordinator stops and passes that reason on to you instead of reading it as nothing to do.

## Why

#577: `ateam state next --milestone 'v0.4.13'` matched only a whole title and printed `next: none (no open issue in milestone)`, the same line a truly empty milestone gives. On 2026-12-02 a coordinator given `/coordinate v0.4.13` could have stopped on it; the miss was caught only by reading the milestone list by hand.

## What Changes

1. `internal/state/next.go`: the scoped lookup takes the open-milestones list, adds the prefix match and the two new reasons (D1–D3).
2. `cmd/ateam/main.go` `runStateNext`: exits 1 on the two new reasons; the flag's help names the prefix.
3. Harness spec: *Milestone-scoped next issue* is modified to say so, keeping its three scenarios and adding four.

## Scope & Non-Goals

- **In-bounds:** the files above, `internal/state/next_test.go`, `cmd/ateam/main_test.go`, this change's spec delta.
- **Non-goals (issue's *Not asked*):** fuzzy or case-insensitive prefix matching; any change to how a whole title resolves; milestone numbers; the coordinator contract and coordinate skill, which already stop on every reason but `milestone has no order` and keep its reason for the owner.

## Definition of Done

- Table rows for whole title, unique prefix, prefix not followed by a space, case-mismatched prefix, ambiguous prefix, no match, and a listed milestone with no open issue; a CLI test that the two new reasons exit 1. `task mutate:check` `detection` on the space boundary and on the exit code.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
