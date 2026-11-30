# Proposal: notify-host-env-516
Approved-by: Coby Leuschke (2026-11-30) sha256:66185871cd41

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Every notify command a reviewer is handed names its host.** When a review is requested, the finish line in the launch prompt and both commands in a re-review message start with the host setting, so a reviewer whose shell drops the host variables (a codex shell set to inherit only core variables) still reaches the author instead of exiting with "the host resolved to cli".
- **A team can name the ateam command its reviewers run, in its committed settings file.** A repository that keeps the pinned binary behind a wrapper sets it once; those same commands then use the wrapper instead of a bare `ateam`. With nothing set, they say `ateam`, as today.
- **The three shipped host launch texts take the notify command from ateam instead of spelling it out.** This edits the host manifests, which are gate files, so this pull request needs your gate-change approval and merges after the others that touch none of them (it is third in the milestone order, before #515, which also edits the herdr manifest).
- **The herdr launch text also tells the reviewer its own pane.** The reviewer cannot read its pane id once its shell drops the herdr variables, so the text passes the new pane's id as the reviewer's own session, and the author can send it the next round.

## Why

#516. On the first live herdr review (C360Studio/semsource#486), a codex reviewer's shell had neither `ATEAM_HOST` nor `HERDR_*` (`shell_environment_policy.inherit = "core"`), so `ateam review notify` resolved the host to `cli` and exited 1. The re-review message ateam itself builds (`cmd/ateam/reviewlaunch.go:441`) has the same gap and names a bare `ateam`, which is not on `PATH` where the pin sits behind `scripts/ateam`. Both re-review rounds were corrected by hand.

## What Changes

1. `.agents/ateam.json` gains an optional `ateam_command` key (default `ateam`).
2. `ateam review request` gains a `{notify}` placeholder, `ATEAM_HOST=<host> <ateam command> review notify`, for manifest text; the re-review text uses the same prefix for both of its notify commands.
3. `.agents/hosts/{enjoy,herdr,t3code}.toml` use `{notify}`; herdr's text adds `--from <new pane id>`.
4. Spec deltas: model-review (re-review text) and harness (manifest placeholder, team settings key). Docs: `docs/adoption.md` lines for the key and the placeholder.

## Scope & Non-Goals

- **In-bounds:** `cmd/ateam/reviewlaunch.go`, `internal/state/settings.go`, the three host manifests, their tests and docs.
- **Non-goals:** the messages sent back to the author (`notifyText`, `declineText`, which name `ateam state sync` and `ateam review request`); hook and MCP commands; `review notify`'s own host detection; herdr launch flags (#515); the review prompt per agent (#514).

## Definition of Done

- Tests with `task mutate:check` detections: the expanded `{notify}` names the host and the configured command; an absent key keeps `ateam`; an invalid `ateam_command` fails `ateam doctor --check`; the re-review text carries the prefix in both commands; each shipped manifest's launch text expands `{notify}` and herdr's names `--from`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; owner gate-change approval at the live head; change archived per the Close rule.
