# Proposal: coordinate-hc-recipes-541
Approved-by:

## Track

`quick`: it adds no Requirement (it extends scenarios of *Optional coordinator role*), touches one capability (`harness`), adds no exported surface (shipped skill and contract sentences change; no command, flag or file is added), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The herdr app launch recipe for developers and judges lives in the coordinate skill, not in `herdr.toml`** (D1). Step 2 says: run `hc run --bg --json --outlive-parent --name dev-<n>-<S> --label role=developer --label issue=<n> --cwd <repo root>`, then the agent CLI with the model and effort flags `herdr.toml` `[launch]` gives a reviewer (without `env ATEAM_ROLE=review`), the prompt last, then `hc read` to confirm it arrived; a judge takes `judge-<n>-<S>` and `role=judge`. So a coordinator that ends leaves its developers running, the owner can find each terminal by name and label, and codex runs unattended with the flags already proven for reviewers. The other option, a new key in the gate file `herdr.toml`, needs your gate approval and collides with #539 (PR #559) and #558 (PR #561) in that file.
- **A claude developer or judge gets no permission flag** (D2): it runs `claude --model M --effort E`, as this run did, under your own configured permission mode. An action that mode refuses is handed off `blocked`, never retried. The other option, `--dangerously-skip-permissions`, gives an unattended run your full user rights.
- **The coordinator writes the wake-up as a literal command in the launch prompt** (D3): for a manifest whose `[notify]` is a command, it substitutes its own id for `{return_to}` and appends the message (under hc: `hc send <id> '<message>'`); for tool text, it passes the text. The run retries a refused send once after `hc wait <id>` and never uses `--force`, which can answer the coordinator's open dialog. `hc send` exiting 0 counts as delivered. Because a send is refused while the coordinator asks you something, the coordinator runs `ateam state sync` after each answer of yours and reads any handoff newer than its last read. The other option, an `ateam notify` subcommand, adds a command adopters see and moves this to the design track.
- **Your messages name hc terminals, not links** (D4): under hc, the owner message gives each developer run's terminal name, as `hc attach <name>` or "select terminal `<name>` in the herdr app", where it gave Enjoy's conversation link.
- **Gate-file approvals and refused auto-merge arms go to the developer terminal** (D5). The owner message sends a gate-file yes only there, as protocol § 4 already requires. When the developer's host refuses `gh pr merge --squash --auto`, the developer contract has it hand off `blocked` naming the refusal, as it does for a refused `Approved-by:`; the coordinator then offers you two routes: confirm in that terminal, or arm it yourself.
- **A relayed proposal approval must name its own digest** (D6): the coordinator passes your words on only when they name that proposal's digest, one digest per proposal when one reply covers several, and never adds a digest itself. Otherwise it asks again or points you to the developer terminal. This only matters while `hold_my_beer` is off, since a judge approves when it is on.
- **The review-pr skill says to post the record with `gh`, not a connector tool** (D7), because an unattended run cannot approve a connector call.

## Why

#541: the coordinate skill was written for Enjoy. Under the herdr app (`hc`), coordinator-started runs lack unattended flags, unique names and `--outlive-parent`; the `[notify]` line is left for each run to expand; the owner message points to conversation links hc does not have. Dogfood comments on #541 from the v0.4.12 run add: refused wake-ups (exit 9 while the coordinator had a dialog open), relayed approvals that the developer's host refused, gate approvals the owner could not route, refused auto-merge arms, and a reviewer posting through a connector.

## What Changes

1. `.agents/skills/coordinate/SKILL.md` steps 2 and 4 and Hold-my-beer, and its template in `internal/bootstrap/templates.go`: D1, D3, D4, D5, D6.
2. `.agents/contracts/developer.md` and `developerContract` (`internal/bootstrap/review.go`): D2, D5's refused arm.
3. `.agents/skills/review-pr/SKILL.md` and both its templates: D7.
4. Harness spec: scenarios under *Optional coordinator role*, asserted by shipped-text tests in `internal/bootstrap/coordinator_test.go`.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** any `.agents/hosts/` manifest (#539, #558); `ateam review notify` and the reviewer launch prompt; Enjoy and T3 Code launch recipes beyond the generic `[notify]` rule; whether `ateam review notify` set `ateam/review-record` before it failed under the old herdr manifest (#541 comment, not checked).

## Definition of Done

- Shipped-text tests assert each new sentence; a non-destructive mutation of a template string shows `detection`; parity keeps repo files equal to templates.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
