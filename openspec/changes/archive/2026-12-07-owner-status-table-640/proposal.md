# Proposal: owner-status-table-640
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:0e4133b952f3

## Track

`quick`: coordinate skill text and its phrase test only. It adds no Requirement and touches no capability under `openspec/specs/`, adds no command, flag, file or setting, and touches no gate file, boot path or durability path. Files: `.agents/skills/coordinate/SKILL.md` (shipped by `ateam init` from this copy), `internal/bootstrap/coordinator_test.go`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Every owner message has the same four parts, in this order** (recommended): what changed (1–5 bullets, each naming the issue, its run, the head sha and the record or ruling link); then either each waiting gate, laid out as today, or the line "Nothing is waiting on you."; then the status table; then a `Merge order:` line, only when the order changed. Queue-check findings, the reference blocks and the closing skipped/risk lines stay where they are, after the table. The other option adds the table only and leaves the rest of the message free-form.
- **D2. The table is `| Issue | Run | PR | State |`, one row per unit, in merge order** (recommended). It leads with the issue and the developer run's terminal or conversation link, as owner messages already do, and keeps the PR as a column you can click. The other option is the issue's `| Issue | PR | State |`, without the run.
- **D3. The State cell uses a fixed set of short phrases where one fits** (recommended): `Merged <sha>`, `Proposal awaiting approval`, `Question waiting on you`, `Judge <run> ruling on <what>`, `Developer implementing`, `In review (<run>)`, `Round-N review`, `Developer fixing round-N findings`, `Approved; archiving, then auto-merge`, `Green; holding for #x, #y`, `Draft; holding for #x`, `Gate files: waiting on your yes at <sha>`, `Blocked by flake #n`. The other option makes the list an example only.
- **D4. Merged units stay in the table until the milestone closes** (recommended), so the table shows the whole milestone's progress; this milestone has six issues. The other option drops a merged row after the first message that shows it.
- **D5. The table stays in chat; the coordinator's handoff is unchanged** (recommended). The handoff's Addresses line is one field that pickup shows truncated to one line, and the coordinator has no pull request for it to post on, so a table there would not render. The other option puts the same table in the handoff's Addresses field.
- **D6. No `ateam state queue-table` command** (recommended). The table needs run names and states the cache does not hold, and the feature freeze in #705 holds new mechanism until v1. The other option files it as a separate issue under consideration.

## Why

#640: over about 100 owner updates in semsource milestone I, a fixed table at the end of each message let the owner track every unit without rebuilding state from prose, and the owner asked for it to become the suggested format. Step 4 of the skill says what a gate message holds, not how a progress message is laid out.

## What Changes

1. `.agents/skills/coordinate/SKILL.md` step 4: one paragraph with D1–D4's layout, table and phrases.
2. `internal/bootstrap/coordinator_test.go`: its phrase list gains the new paragraph's key phrases.

## Scope & Non-Goals

- **In-bounds:** the files named under Track.
- **Non-goals:** the coordinator's handoff (D5); any `ateam` command (D6); the developer, reviewer and judge contracts. Open PRs #707 (#642) and #712 (#641) also edit this skill; this change merges onto whichever lands first.

## Definition of Done

- The skill states the layout; `ateam doctor --check` parity green; the phrase test covers it and fails against the old text.
- `task verify` green; change archived per the Close rule.
