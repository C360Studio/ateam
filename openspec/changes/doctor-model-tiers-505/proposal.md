# Proposal: doctor-model-tiers-505
Approved-by: Coby Leuschke (2026-11-29) sha256:1fc8988a710a

## Track

`design`: it adds a spec Requirement and a new `ateam doctor --models` flag that adopting repositories run. It touches no gate file: the reference table lives in `internal/bootstrap`, and doctor only reads `.agents/review-policy.json`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Every doctor run compares your model table with the one ateam ships.** It warns when the two put a model in different tiers, and when ateam lists a model you do not. It never fails the check and never edits your policy. Fixing the table stays a reviewed, gate-approved change.
- **Every doctor run reads the models your hosts are set to use and warns on any that your table does not rank.** That covers the Claude settings and agent files, the Codex config and its profiles, and the Gemini settings, both in the project and in your home directory.
- **`ateam doctor --models` asks each provider which models it serves, using the API key already in your environment.** It warns on a newer model in a family you list (a new Astra next to the old one) and on an exact model ID the provider no longer serves. It also checks the models named on your last 20 merged pull requests. The answer is cached for 24 hours, so repeat runs make no calls. A provider without a key is skipped and the report says so.
- **Plain `ateam doctor` makes no network call.** It runs in `task verify` on CI, so the provider lookup only happens when you ask for it.
- **ateam's own table is fixed in a separate gate-approved pull request.** That one adds the models a first `--models` run reports, starting with the Astra that semengine was missing. This change ships the check, not the data.

## Why

#505. semengine, pinned at v0.4.9, ran a judge on `codex:gpt-6-sol`. Its policy ranks that model `frontier`, while ateam's ranks it `workhorse`, so the judge passed as frontier. A newer Astra was in neither table. Doctor never reads `model_tiers` (`cmd/ateam/main.go:650-736`), so the drift stayed silent until a run was mis-ranked.

## What Changes

1. `internal/bootstrap`: an embedded reference `model_tiers`, a comparison with the repo's policy, and a test that the reference equals ateam's own policy.
2. `internal/bootstrap`: host-config model discovery, checked against the policy's tiers with the merge gate's loose matching.
3. `cmd/ateam`: `doctor --models` adds a provider model-list lookup, cached in `.ateam/models.json`, and a recent-PR line scan. Both report warnings only.
4. Model-review spec delta: one ADDED Requirement.

## Scope & Non-Goals

- **In-bounds:** the above, their tests, the spec delta, and `docs/model-review.md` and `docs/adoption.md` lines for `--models`.
- **Non-goals:** editing any policy file; a scheduled `--models` run in CI; route or ADR 0003 role-default changes; ranking models doctor discovers.

## Definition of Done

- Tests that each warning fires, each with a `task mutate:check` detection:
  - a tier disagreement;
  - a reference entry the repo lacks;
  - an unranked host-config model;
  - an unlisted family member and a retired ID, from a fake provider server;
  - a cache hit that makes no request;
  - a provider with no key, reported as skipped.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
