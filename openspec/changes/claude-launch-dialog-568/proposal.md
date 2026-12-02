# Proposal: claude-launch-dialog-568
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:83af0ce33fd7

## Track

`design`: it edits a gate file, `.agents/hosts/herdr-cli.toml`. One capability (`model-review`), no new Requirement. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A Claude agent started under the herdr CLI gets its first task when it starts, not typed in afterwards** (D1). Claude Code's startup notices can no longer leave the task sitting unsent in the input box, so a launched Claude reviewer, developer or judge starts working without anyone pressing Enter in its pane. Codex and Gemini launches stay as they are.
- **The coordinator's launch instructions point to the herdr CLI file for these steps instead of listing them** (D2), so a coordinator does not send the task a second time to a Claude agent that already has it.
- **The live check downloads herdr 0.9.5 only after you say yes in this developer's session, into a scratch folder, and checks its fingerprint against the published one before running it** (D3). It then starts one cheap Claude agent through herdr and reads it back through herdr. This shows the task arrives intact. It cannot make Claude Code show an update notice on demand. Only a Claude agent started and read through herdr 0.9.5 counts; a run through the herdr app or plain Claude does not pass the check. If herdr cannot be driven here, or you say no, the change stops and asks you.

## Why

#568: under the herdr 0.9.5 CLI, a coordinator launched a Claude developer for semsource #524. `herdr agent prompt` typed the task into Claude Code's input box while the startup notices showed, and nothing was submitted. The run stalled until someone pressed Enter. The herdr app is not affected, because it already passes the task as an argument. #567 (codex) is the sibling launch bug.

## What Changes

1. `herdr-cli.toml`'s `[launch] tool`: for claude, the task is claude's last argument on `herdr agent start`, and `herdr agent prompt` is used only for the other agents.
2. The coordinate skill (`SKILL.md` and its `templates.go` mirror) defers to the manifest's calls instead of "three calls … then `agent prompt`".
3. The `shipped-herdr-cli` test and the `model-review` *Shipped manifests* scenario name the claude form.

## Scope & Non-Goals

- **In-bounds:** `.agents/hosts/herdr-cli.toml`, `.agents/skills/coordinate/SKILL.md`, `internal/bootstrap/templates.go`, `cmd/ateam/reviewlaunch_test.go`, this change's spec delta.
- **Non-goals:** reading the pane back and pressing Enter (issue's suggestion; D1-b), codex and gemini launches, the herdr app manifest, notify and wake-up sends to running agents, Enjoy and T3 Code.
- **Shared with #567 (PR #572):** `.agents/hosts/herdr-cli.toml:27`. #572 edits that line's codex clause; this change edits its claude clause and the `agent prompt` step.

## Definition of Done

- The test requires the claude form in `herdr-cli.toml`. `task mutate:check` reports `detection` with the old `agent prompt`-only text restored (cp + SHA-256).
- The live check per D3, with its pane text quoted in the PR.
- `task verify`, `ateam doctor --check` and `ateam bench --selftest` are green. The owner's `gate-change-approved` is on the final head, and the change is archived per the Close rule.
