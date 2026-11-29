# Tasks: doctor-model-tiers-505

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 Reference tiers (D1, D2). Premise: `CheckDeprecatedPolicyKeys` `internal/bootstrap/review.go:189-198` is the warning-only pattern; `runDoctor` `cmd/ateam/main.go:676-678` appends warnings. Accept: a policy putting `codex:gpt-6-sol` in `frontier` warns naming both tiers; a reference entry missing from the policy warns; no policy, or an unparsable one, warns nothing; a test fails when `reference-tiers.json` differs from `.agents/review-policy.json`; `task mutate:check` detection. Done: `TestReferenceTiersMatchPolicy`, `TestCheckReferenceTiers`; mutate detection on the disagreement and missing-entry branches.
- [x] 2.2 Host-config models (D3). Premise: `codextrust.go:17-36` reads `~/.codex/config.toml` with `toml`; `Policy.tier` `internal/review/compare.go:118-128`. Accept: with `HOME` and the repo in temp dirs, an unranked model in each source warns naming the file; `inherit` is skipped; missing files are silent; `task mutate:check` detection. Done: `TestCheckHostConfigModels`; mutate detection on the `inherit` skip and the profile loop. Gemini reads `model.name` and a bare `model` string.
- [x] 2.3 `doctor --models` provider lists and cache (D4). Premise: `runDoctor` flag set `main.go:651-655`; `.gitignore:2`. Accept: against an `httptest` server per provider, an unlisted `gpt-6.2-astra` beside a listed `gpt-6-astra` warns; a listed digit-bearing ID not served warns *Retired*; an alias does not; a cache younger than 24 h makes no request (the server counts hits); no key prints `not checked: no key`; the key never appears in the output or in `.ateam/models.json`; `task mutate:check` detection. Done: `TestCheckProviderModels`; `TestCheckProviderModelsNoKey`, `TestModelFamily`; a keyed two-page fixture per provider; mutate detection on the cache TTL, newer-version comparison, one-word family skip, digit-only retired check, Gemini `models/` prefix and Gemini paging.
- [x] 2.4 `doctor --models` PR scan (D5). Premise: `ReadPullBody`/`Implementers` `internal/review/gate.go:219-245`. Accept: a fake forge serving a merged PR with an unranked `implemented-by:` model warns naming the PR; `task mutate:check` detection. Done: `TestCheckRecentPRModels`; GitHub and Gitea fixtures whose first page is all closed-unmerged; mutate detection on the merged filter, the HTTPS check, paging past an unmerged page, the 5-page cap and the merge-time sort; `TestCheckRecentPRModelsMergeOrder` (round 2) pins old merges updated today hiding a newer merge and the update-before-oldest-merge stop, with mutate detection on both.
- [x] 2.5 Docs (`docs/model-review.md`, `docs/adoption.md`) and spec delta. `task verify`, `ateam doctor --check`, `ateam bench --selftest`. Done: docs lines added; see the PR for verify evidence.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge.
