# Proposal: q3-placement-678
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:c75b0f281266

## Track

`quick`: one existing `harness` Requirement changes in place; no new Requirement, cache field, exported surface, boot path, durability behaviour or gate file.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Placement records stay decisions; only queue-check stops counting them** (D1, recommended (a)). An owner's dated note placing an issue in a milestone (as on #508 and #476) still shows under "Recent decisions" at session start. When an issue has both a placement note and a substantive ruling anywhere in its comments or body, including a later line of the same comment, the ruling is the one recorded, even when the placement is newer; the placement is recorded only when nothing else is. `queue-check` then does not report a `status:needs-decision` issue as decided when all it has is a placement record. Cost: such an issue with an older ruling and a newer placement lists the ruling, not the placement, in "Recent decisions". Option (b) keeps the newest line for the summary and adds a second cached field holding the newest substantive ruling for `queue-check`; that field needs its own copy of the #479 cache reconciliation (the resolved marker, unread-comment and closed-issue retention), which is the cost (a) avoids.
- **A placement record must name the issue's own milestone** (D2, recommended (a)). A recorded line is a placement record when its text after the first colon starts with `placed in`, `placed on`, `placed at` or `scheduled in`, and the line names the first word of the milestone the issue is in now (for example `v0.4.17`). So `Ruling: placed on hold until the gate lands` stays a ruling. Nobody has to reword anything: an existing note that fails this test keeps counting for `queue-check` as it does today. Option (b) drops the milestone test and accepts the verb alone, which misreads that ruling.
- **An explicit ruling beside a placement wins, on the same line or a later one, and its line is kept whole** (D3, recommended (a); amended 2026-12-07 per judge ruling https://github.com/C360Studio/ateam/pull/699#issuecomment-7488099119). Every matching line of every comment is scanned. A placement record carrying an explicit `Decision:` or `Ruling:` after its first colon is substantive, even when the marker's own text has placement syntax. It is selected immediately in the newest-comment-first scan and the entire line is stored, uncut, in the existing decision field; its suffix is never reclassified. Q3 classifies the whole stored line using the current milestone; no new cache field is added. For the session summary and the Q3 message only, such a combined line is displayed from its marker and then cut to the existing 120-character limit (`Owner decision 2026-12-07: placed in v0.4.17 Cleanup. Ruling: keep the cap.` is stored whole and shown as `Ruling: keep the cap.`); other decisions display as before. A placement with only a reason sentence, as on #508 and #476, is not a ruling: a second sentence alone is no evidence. One limit, which the owner accepted on 2026-12-07 ("#678: accept the prose-only limit", relayed verbatim by the coordinator): a placement line that rules in prose with neither marker (`placed in v0.4.17 Cleanup; keep the cap`) counts as a placement for `queue-check`, though the summary still shows it; the placement notes surveyed on the forge since 2026-11-01 carry only reasons. Option (b) reads any second sentence as a ruling, which re-breaks #508 and #476. The amendment replaces storing only the text from the marker, which made a combined line and a standalone `Ruling: placed on hold until v0.4.17 …` (a placement under D2) the same stored string, so Q3 could not honour both D2 and D3.

## Why

#678: in the v0.4.16 run, Q3 reported a `status:needs-decision` issue as decided because of a milestone placement note. The reader treats any dated `Owner decision` line as a ruling, and owner placement notes use that form (#508, #476: `Owner decision 2026-12-03 (recorded by claude on the owner's approval): placed in v0.4.17 Cleanup. …`). `TestFindDecisionLineGrammar` (`internal/state/forge_test.go:684`) shows the line matching. #477's `Milestone placement only, …` note already does not match and must stay that way.

## What Changes

1. `internal/state/forge.go`: `extractDecisionSummary` takes the newest substantive line (comments newest first, then body, then a `decision:` label) and falls back to the newest placement record; every line of each comment is scanned and every decision is stored uncut; one helper says whether a line is a placement record for a milestone, and a placement line carrying `Decision:` or `Ruling:` is selected at once and stored whole. The session summary and the Q3 message display such a line from its marker, then cut to 120 characters.
2. `internal/state/queuecheck.go` Q3: skip a card whose decision is a placement-only record for its milestone (a placement with no marker after its first colon).
3. Tests in `internal/state/forge_test.go` with the real #477, #508 and #476 comments as fixtures.
4. The `harness` Requirement *Recorded decision lines* gains the rule and scenarios.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** how anyone words placement notes; the board UI; Q1, Q2 and Q4–Q7; the #479 reconciliation, which keeps reading the one decision field.

## Definition of Done

- The new cases fail against today's code and pass after (`task mutate:check`, `detection`).
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
