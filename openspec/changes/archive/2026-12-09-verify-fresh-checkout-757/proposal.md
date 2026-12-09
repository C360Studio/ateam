# Proposal: verify-fresh-checkout-757
Approved-by: cglusky (2026-12-09) sha256:ec33b989ae6b

## Track

`quick` under the recommended option: no design trigger applies. The change edits two skills' prose, adds no Requirement or exported surface, touches no gate file and no boot or durability path. Option (b) below edits `Taskfile.yml`, a gate file, so choosing it moves this change to the `design` track (a `design.md`) and adds the owner's gate-files yes before merge.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A fresh checkout installs locked dependencies as a documented first step** (recommended (a)). The `review-pr` skill, which every reviewer reads before its first `task verify`, and ateam's `preflight` skill say: in a fresh checkout, run `npm ci` in each package directory whose tests `test:spec` scans before the first `task verify` (`npm ci --prefix ui` in ateam). A reviewer or developer following the skill no longer loses a `task verify` run; `task verify` itself is unchanged and still stops with the same message when skipped. `review-pr` ships unchanged to adopting repositories, so its wording names the rule and gives ateam's command as the example. Option (b): `verify` depends on a new `ui:ci` task that runs `npm ci` in `ui/` when `ui/node_modules` is missing; nobody has to read anything, but `task verify` then needs the network in a fresh checkout, a stale `node_modules` is still not refreshed, and the gate-file and design-track costs above apply.

## Why

#757: `task verify` runs `test:spec` third, and `ateam test-spec` needs TypeScript from `ui/node_modules` to read Vitest and Playwright citations. A fresh checkout has none, so the first `task verify` stops with `typescript is not installed for ui/e2e/board.spec.ts: run npm ci in ui`. All four codex reviews of v0.6.0 code PRs (#750, #754, #753, #762) paid that retry. The message is clear: this costs a run, never a wrong result.

## What Changes

1. `.agents/skills/review-pr/SKILL.md`: one clause before "run `task verify` in the checkout".
2. `.agents/skills/preflight/SKILL.md`: one bullet under § 1 for a fresh checkout or worktree.

## Scope & Non-Goals

- **In-bounds:** the two skills above and this change.
- **Non-goals:** `Taskfile.yml` and CI (CI already runs `npm ci`); the adopter `preflight` template in `internal/bootstrap/templates.go`, which names no package manager; `ateam test-spec`'s message, which already names the directory.

## Definition of Done

- Following either skill in a fresh checkout, the documented first step and then `task verify` pass without a retry, shown by a run in a new worktree with no `ui/node_modules`.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
