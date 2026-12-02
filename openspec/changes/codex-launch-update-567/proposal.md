# Proposal: codex-launch-update-567
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:01a17de4dd69

## Track

`design`: it edits the gate file `.agents/hosts/herdr-cli.toml`. One capability (`model-review`), no new Requirement. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A codex agent started through the herdr CLI skips codex's update check at startup** (D1). Codex no longer opens its "update available" screen there, so the task herdr types in reaches codex instead of choosing "Update now" and exiting. Under the herdr app nothing changes: codex gets its task when it starts, and codex already skips that screen then.
- **You update codex yourself** (D2). A codex launched through the herdr CLI keeps the version installed until you run `codex update` or start codex by hand, which still offers the update.
- **The live check runs a private copy of codex with its own settings folder, so it cannot touch your codex install** (D3). That copy starts once without the fix, to show the update screen, and once with it, to show the screen is gone. Nothing is typed into it, and the folder is deleted afterwards. herdr 0.9.5 itself is not installed for this check. That herdr's typed task lands on the update screen rests on codex's source.

## Why

#567: under the herdr CLI, `herdr agent start --kind codex` launched a codex reviewer that updated itself (0.172.0 → 0.173.0) and exited. `herdr agent prompt` had already returned, so no review ran and nothing told the requester. Codex's source at 0.172.0 shows why. Without a task argument it opens an update screen at startup whose default is "Update now". herdr's typed task, ending in Enter, picks that option, and codex exits to run the update. #515 was the other way a codex launch loses its prompt (the hooks-trust dialog).

## What Changes

1. `.agents/hosts/herdr-cli.toml`'s codex clause gains `-c check_for_update_on_startup=false`, the key codex reads before showing that screen. The benchmark runner already passes it (`internal/bench/codex.go:37`).
2. The coordinate skill's developer and judge launches under the herdr CLI follow that manifest's three calls, so they get the flag with no text change.
3. `TestShippedHerdrManifestCodexFlags` asserts the flag in `herdr-cli.toml`'s codex clause only; the `model-review` Requirement *Codex reviewer launch under herdr* names it.

## Scope & Non-Goals

- **In-bounds:** `.agents/hosts/herdr-cli.toml`, `cmd/ateam/reviewlaunch_test.go`, this change's spec delta.
- **Non-goals:** `.agents/hosts/herdr.toml` (D1); a post-prompt pane check with restart and resend; running `codex update` before launch; codex's daemon updater, which never exits a starting session; Enjoy and T3 Code; #568.

## Definition of Done

- The test requires the flag in `herdr-cli.toml`'s codex clause and nowhere else in either manifest; `task mutate:check` reports `detection` when the flag is dropped.
- D3 live check run, its pane lines quoted in the PR, the owner's install unchanged (sha256 before and after).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; the owner's `gate-change-approved` at the final head; change archived per the Close rule.
