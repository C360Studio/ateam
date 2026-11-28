# Proposal: notify-return-to-458
Approved-by: Coby Leuschke (2026-11-28) sha256:9293a783d201

## Track

`quick`: it adds one scenario to an existing model-review Requirement and no Requirement, touches one capability, adds no exported surface (the `--return-to` flag already exists), and touches no gate file or boot path: the change is in `cmd/ateam/reviewlaunch.go`, outside `internal/review/` and `.agents/hosts/`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A reviewer that runs `ateam review notify` without `--return-to` on herdr or T3 Code now gets an error and sends nothing.** Today it sends the "review record landed" message to its own pane or thread and exits 0, so the author never hears and the reviewer thinks it delivered.
- **A `--return-to` that names the reviewer's own session is refused the same way** (exit 2, nothing sent), whether that session comes from the environment or `--from`.
- **The same missing-`--return-to` error also applies on Enjoy (recommended), or leave Enjoy as it is.** On Enjoy, notify today prints `queue_message for conversation ` with an empty id, and `queue_message` with no conversation id queues into the caller's own conversation: the same self-notify. Recommended: apply the error on every host whose manifest has a `[notify]`, command or tool.

## Why

#458, from the whole-repository review at `review/whole/2026-11-28-7629666`. `reviewNotify` defaults its target to `detectHost`'s `return_to` (`cmd/ateam/reviewlaunch.go:465`), which is the caller's own `HERDR_PANE_ID` or `T3CODE_THREAD_ID`; in the reviewer that is the reviewer. The spec sends the message to the launch spec's `return_to`, the implementer. Reproduced: `HERDR_ENV=1 HERDR_PANE_ID=reviewer-pane ateam review notify --record r.md 42` exits 0 and prompts `reviewer-pane`. Every notify test passes `--return-to`, so none caught it.

## What Changes

1. `reviewNotify`: the target is `--return-to` only; the environment still supplies the reviewer's own session for the re-review clause.
2. With no target, a host whose manifest has a `[notify]` (command, or tool per decision 3) exits 2 with the existing `notify needs --return-to on this host` message.
3. A target equal to the reviewer's own session exits 2 and sends nothing.
4. Model-review spec delta: one scenario on "Review notify text"; `docs/adoption.md` notify paragraph gains one sentence.

## Scope & Non-Goals

- **In-bounds:** `cmd/ateam/reviewlaunch.go` (`reviewNotify`), `cmd/ateam/reviewlaunch_test.go`, the model-review spec delta, `docs/adoption.md`.
- **Non-goals:** `ateam review request`, whose `--return-to` default is the implementer's own session and correct; `detectHost`; the host manifests; the `cli` host, which already exits 0 silently with no target; a host with no `[notify]` at all, which prints the message to deliver by hand.

## Definition of Done

- Tests without `--return-to`: herdr env with `HERDR_PANE_ID`, T3 env with `T3CODE_THREAD_ID`, and a tool host each exit 2 and send nothing; `--return-to` equal to the env session or `--from` exits 2; each shown able to fail with `task mutate:check` against the base `reviewlaunch.go`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
