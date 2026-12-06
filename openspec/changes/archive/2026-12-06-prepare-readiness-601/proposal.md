# Proposal: prepare-readiness-601
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:7af7bd135a7b

## Track

`quick`: instruction text only (`.agents/skills/prepare/SKILL.md` step 5 and its shipped copy in `internal/bootstrap/templates.go`) plus the wording test that pins it. It adds no Requirement (the `Prepare skill` Requirement says nothing about announcing readiness), changes no spec, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. When `prepare` says `/coordinate` can start** (recommended: only when every check passes). The closing line says `/coordinate` can start only when `main`'s latest CI run is green, no `queue-check` finding names a prepared milestone or its issues, every prepared milestone's `next --milestone` names an issue, and `ateam state next` reports neither `milestone order ambiguous` nor `milestone order cycle`. Otherwise it names each remaining blocker and says `/coordinate` should wait for it. The other option keeps the line unconditional and only adds "when the milestones are ready", which still lets a red `main` read as ready.
- **D2. Red `main` CI** (recommended: it withholds the announcement). Step 1 keeps reporting it and fixing nothing; step 5 counts it as a blocker, because the coordinator stops on it anyway. The other option reports it but still announces readiness.

## Why

#601 (non-blocking finding in PR #594's approving review): step 5's last sentence announces readiness after step 1 may have found a red `main` run and step 5 itself may have found a queue finding or a `next` naming no issue. It bypasses no control (the coordinator stops on each), but it misleads you.

## What Changes

1. `prepare` step 5, both copies: the last instruction becomes conditional on the four checks in D1 and otherwise reports the remaining blockers.
2. `TestInitShipsPrepareAsCanonical` asserts the new wording.

## Scope & Non-Goals

- **In-bounds:** the two copies above and `internal/bootstrap/prepare_test.go`.
- **Non-goals:** the coordinator contract and coordinate skill (they already stop on each case); `ateam state next` or `queue-check` behaviour; the `Prepare skill` Requirement.

## Definition of Done

- Both copies carry the qualified sentence and parity keeps them equal (`TestInitShipsPrepareAsCanonical`); a mutation dropping the qualification gives `detection`.
- `task verify` and `ateam doctor --check` green.
