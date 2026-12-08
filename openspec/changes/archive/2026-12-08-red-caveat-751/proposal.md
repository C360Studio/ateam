# Proposal: red-caveat-751
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:be175964442b

## Track

`quick`: no design trigger applies. The change modifies one existing `harness` Requirement (*BLOCKED caveat comes only from a Hold line*) and adds no Requirement, touches one capability and no gate file, adds no exported surface, and is off every boot and durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Only the marker word `RED` marks a task red** (recommended (a)). The change queue shows a `RED` caveat when an open task's first line contains `RED` in capitals, or its `Hold:` line leads with `RED`, as today. A task that says `failed`, `failing` or `red` in lower case, such as "a failed read sets `GateFilesUnknown`", shows no caveat. A task whose first line mentions the capital word RED, including inside backticks, still shows a RED caveat. Use lower-case red for a prose mention that should not raise that caveat. Option (b): `RED` only from a `Hold:` line, as #547 did for `BLOCKED`; stricter, but a task written `1.5 RED — integration suite is failing`, the style the existing tests use, stops showing a caveat until its author moves the word into a `Hold:` line.

## Why

#751: `internal/state/openspec.go:220` `redWordRe = (?i)\b(red|failed|failing)\b` turns any open task that specifies failure handling into a `RED` caveat. PR #750 task 2.1 ("a failed read sets `GateFilesUnknown`") was reported `RED`; the coordinator and a judge had to rule it out by hand. The archived `gate-files-pull-request-360` task 4.1 ("one failing without the label") is the same false positive. Same family as #547 (`BLOCKED`).

## What Changes

1. `internal/state/openspec.go`: `redWordRe` matches only the case-sensitive word `RED`; the `ClassifyTaskLine` comment says so.
2. `internal/state/openspec_test.go`: table rows for failure-handling prose (no caveat), lower-case `red` (no caveat), a `RED`-marked task and `Hold: RED: …` (both `RED`); mutation evidence.
3. The spec delta below.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** `HALT` (`(?i)\bhalt(s|ed|ing)?\b`) and `WONTDO` (`deliberate`) have the same prose exposure ("the hook halts on error") but no report of it; not changed here, and filed as an issue only if the owner asks. No new caveat, flag or setting.

## Definition of Done

- A task line describing failure handling raises no caveat; a task marked `RED` and `Hold: RED: …` still raise `RED`. Literal-expectation tests for each; `task mutate:check` `detection` on the regex change.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
