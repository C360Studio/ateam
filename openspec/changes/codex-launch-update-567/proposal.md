# Proposal: codex-launch-update-567
Approved-by:

## Track

`design`: it edits two gate files, `.agents/hosts/herdr.toml` and `.agents/hosts/herdr-cli.toml`. One capability (`model-review`), no new Requirement. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A codex agent started by ateam under herdr skips codex's own update check at startup** (D1). When codex is older than its latest release, it no longer updates and exits before its task arrives; it starts at the version you have and takes the task. This covers reviewers and the developers and judges the coordinator starts, under the herdr app and the herdr CLI.
- **You update codex yourself** (D2). A launched codex keeps running the version installed until you run `codex update` or start codex by hand, which still offers the update.
- **The live check starts one codex in a scratch herdr app terminal with the check off and reads the pane** (D3). If the check does not hold, codex updates itself to the latest release there, which it would do on your next start anyway; the change then stops and comes back to you rather than adding a restart step.

## Why

#567: under herdr, `herdr agent start --kind codex` launched a codex reviewer that updated itself (0.172.0 → 0.173.0) and exited. `herdr agent prompt` had already returned, so the task went to the shell and no review ran, with nothing telling the requester. #515 was the other way a codex launch loses its prompt (the hooks-trust dialog).

## What Changes

1. The codex clause of both herdr manifests' `[launch] tool` gains `-c check_for_update_on_startup=false`, the key the benchmark runner already passes (`internal/bench/codex.go:37`).
2. The coordinate skill's developer and judge launches reuse those flags as written today; no text changes there.
3. `TestShippedHerdrManifestCodexFlags` asserts the flag in both codex clauses; the `model-review` Requirement *Codex reviewer launch under herdr* and its scenario name it.

## Scope & Non-Goals

- **In-bounds:** `.agents/hosts/herdr.toml`, `.agents/hosts/herdr-cli.toml`, `cmd/ateam/reviewlaunch_test.go`, this change's spec delta.
- **Non-goals:** a post-prompt pane check with restart and resend (issue option 2); running `codex --version` or `codex update` before launch (option 1); codex's standalone package auto-updater; Enjoy and T3 Code, which run codex through their own app servers; #568 (claude's first prompt behind a dialog).

## Definition of Done

- `TestShippedHerdrManifestCodexFlags` requires `-c check_for_update_on_startup=false` in both codex clauses; `task mutate:check` `detection` with the flag dropped from one manifest.
- Live check per D3, its pane text quoted in the PR.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; the owner's `gate-change-approved` at the final head; change archived per the Close rule.
