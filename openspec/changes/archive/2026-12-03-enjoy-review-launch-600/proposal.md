# Proposal: enjoy-review-launch-600
Approved-by: Coby Leuschke (2026-12-03) sha256:759343a566cb

## Track

`design`: the change edits `.agents/hosts/enjoy.toml`, a gate file (`scripts/gate-files.sh:24`), so the merge needs the owner's `gate-change-approved` on the live head as well as this approval.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The Enjoy launch text always tells the reviewer where the harness lives** (recommended). Every reviewer Enjoy starts is told to read the review-pr skill and the reviewer contract from the default branch when its starting folder lacks them or the pull request edits them, and to review in its own detached checkout. A reviewer then never depends on which branch your main project folder has checked out. Alternatives: `ateam review request` checks the main folder and adds the line only when the skill is missing (more code, no gate file), or a docs sentence only (the failure stays).
- **D2. `ateam doctor` warns an adopter whose copied Enjoy manifest lacks that line** (recommended). Adopters copy host manifests by hand and keep them across upgrades, so without the warning their reviewers keep the old launch. It is a warning, never a failure.
- **D3. The adoption guide's hosts section says why the line is there** (recommended): Enjoy starts a reviewer in the main project folder on whatever branch it has.

## Why

#600, seen on semboids#36: Enjoy's `start_conversation` starts the reviewer in the main project folder. When that folder's branch predates the harness, `/review-pr <n>` names a skill that does not exist there, and neither do `AGENTS.md` or the reviewer contract. The implementer worked around it by hand.

## What Changes

1. `.agents/hosts/enjoy.toml` `[launch] tool`: one sentence after `{prompt}` (gate file).
2. `cmd/ateam/doctorhosts.go`: one `hostManifestRule` for `enjoy`; a case in `cmd/ateam/doctorhosts_test.go`.
3. `openspec/specs/model-review/spec.md` scenario *Shipped manifests* (MODIFIED via a delta) and a test asserting the shipped text.
4. `docs/adoption.md` § Optional review launch hosts: one sentence.

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** the herdr, herdr-cli and T3 Code manifests (they start in a checkout that carries the harness); `reviewPrompt` in Go; making the reviewer read the base branch's skill on every host when a PR edits it (the issue's *Related* note; file separately if wanted).

## Definition of Done

- Shipped `enjoy.toml` carries the sentence; doctor warns on a copy without it, and a non-destructive mutation dropping the rule shows `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; owner's gate approval on the live head; change archived per the Close rule.
