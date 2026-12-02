# Proposal: gate-release-571
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:9a960bc725c5

## Track

`quick`: it adds no Requirement (it modifies *Coordinator merge plan* and its scenario *A gate-file pull request goes last*), touches one capability (`harness`), adds no exported surface (one sentence of the shipped `coordinate` skill changes; no command, flag or file is added), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Once released, a gate-file PR stays first until it merges** (recommended). A PR approved after the coordinator released it merges after it, so the head you approve is the head that lands, and you are asked once. The other option keeps it last at every release, as step 3's order says today: each PR approved while it waits merges first, moves `main`, and makes your `gate-change-approved` stale, so you approve again after each one.
- **The coordinator asks you for a gate-file approval only after it has released that PR** (recommended): its developer has merged `main` and handed off `blocked` naming the live head, which is what the developer contract already does. Asking earlier names a head that the merges ahead of it will move.
- **Unchanged: a gate-file PR still waits behind every PR approved before it** (your ruling on #451, D2). It is released once it is the first approved PR in the order, so a slow approval never holds up PRs that were already approved.

## Why

#571, split from #543 (comment 5). Coordinate step 3 says both "a PR touching a gate file last" and "release no other while it waits for the owner's approval". In the v0.4.12 run the owner approved #545 at 6116887 just as #550 was approved; by the order #550 should have gone first, which would have forced #545 to merge `main` and made the approval stale. The coordinator let #545 go first, against the skill, to avoid asking twice.

## What Changes

1. `.agents/skills/coordinate/SKILL.md` step 3, last sentence, and its copy in `internal/bootstrap/templates.go`: release the gate-file PR once it is the first approved PR in the order, telling its developer to merge `main`, hand off `blocked` naming its live head, and arm once the approval is posted and its required checks pass; ask the owner only then; from its release until it merges it stays first, and a PR approved after it waits.
2. Harness spec: *Coordinator merge plan*'s order sentence and its gate-file scenario, with the shipped-text literal in `TestInitShipsCoordinatorMergePlan`.

## Scope & Non-Goals

- **In-bounds:** the two copies above, `internal/bootstrap/coordinator_test.go`, this change's spec delta.
- **Non-goals:** where and by whom the approval is given and posted (#541, #453, shipped); the developer contract, which already asks for the approval after release and arms once it is posted; the coordinator contract's gate-file stop (#582, PR #587); step 4's owner message; any gate file.

## Definition of Done

- The shipped-text test asserts the new sentence; a non-destructive mutation of the template string shows `detection`; parity keeps the repository file equal to the template.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
