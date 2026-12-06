# Proposal: state-once-619
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:811f38b6c36a

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Only this repository's `AGENTS.md` and `.agents/rules-index.md` change; what `ateam init` writes for adopters stays as it is** (recommended). Adopters' files are already shorter and are edited by open PR #668. The Close row stays word for word, because a test requires it to match the copy init writes. The other option also shortens the shipped rows, which waits for #668 and changes adopters' text.
- **D2. Five long rules become one short obligation plus a link to the section that owns the procedure** (recommended): the reviewer's blocking bar, proposal approval, the design track, the gate-file approval and the live merge gate. Every agent still loads each rule and knows where its procedure lives, and nothing the rule binds is dropped from the linked section. The gate-file row keeps its full list of gate files, which a test compares with `scripts/gate-files.sh`. Each row keeps its enforcement column, so the map from rule to what enforces it is unchanged. The other option shortens only the reviewer row #619 names.
- **D3. In those five rows the rules index uses the same rule text as `AGENTS.md`** (recommended), so the two files stop disagreeing there. The other option keeps the index's longer wording.

## Why

#619, option 1 as the owner decided on 2026-12-06 (issue comment 7462923089), within the judge's scope ruling: state each procedure once in its owning contract or protocol section, require the reader to follow the link, and keep the rule-to-enforcement mapping. `AGENTS.md`'s reviewer row (1,406 B) restates the reviewer contract's blocking bar, and the proposal, design, gate-file and merge-gate rows restate protocol § 2 and § 4. The index restates them again at greater length (1,672 B for the reviewer row).

## What Changes

1. `AGENTS.md` and `.agents/rules-index.md`: the five rows' rule cells are replaced with the wording in `tasks.md` 2.1. Gate and enforcement cells, row counts and section titles are unchanged.
2. No Go, template, spec or contract change. If a test pins a removed phrase, the phrase moves only when the owning section already states it.

## Scope & Non-Goals

- **In-bounds:** the two files above.
- **Non-goals:** the shipped templates and the Close row (D1); `parseRuleSectionCounts`, `TestGateFileListParity` and every other check; the reviewer and developer contracts and `.agents/protocol.md`, which already hold each procedure; options 3 and 4 of #619.

## Track

`quick`: it adds and changes no spec Requirement, touches no capability, exported surface, boot path, durability or ack behaviour, or gate file.

## Definition of Done

- Each replaced obligation is still stated in the linked section, checked phrase by phrase in `tasks.md` 2.2.
- Before and after byte counts for both files and for each role's required reads are reported.
- `task verify` and `ateam doctor --check` green.
