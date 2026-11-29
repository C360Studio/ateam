# Design: doctor-model-tiers-505

Drafted by claude (claude-opus-5-5, high) with the read-only design skill, from #505 and the owner's ruling of 2026-11-29: all three layers in the first change. Line numbers are at `39a5302`.

## Context

- `cmd/ateam/main.go:650-736` (`runDoctor`) collects violations and warnings. No check reads `model_tiers`. `:701-702`: doctor runs in `task verify` on CI, so it makes no forge call.
- `internal/bootstrap/review.go:189-198` (`CheckDeprecatedPolicyKeys`) is the existing doctor reader of `.agents/review-policy.json`. It parses with `review.ParsePolicy` (`internal/review/policy.go:119`) and returns warnings only.
- `internal/review/compare.go:114-128`: `loose` and `Policy.tier` match `provider:model` ignoring case and spacing. A run whose model is in no tier passes "unranked" only against another unranked run (`:49`).
- `internal/bootstrap/codextrust.go:17-36` already reads the user's `~/.codex/config.toml` with the `toml` module in `go.mod`. A missing file is "not checked", never a violation.
- `internal/review/gate.go:219-245`: `ReadPullBody` and `Implementers` read a PR's `implemented-by:` runs as the merge check does.
- `.agents/review-policy.json:3-7`: ateam's own tiers put `codex:gpt-6-sol` in `workhorse`, and list no `gpt-6.2-astra`, `claude-fable-5-2` or `claude-haiku-5-5`. `go:embed` cannot reach it from a package directory.
- `.gitignore:2` ignores `.ateam/`, the runtime cache.

## Goals / Non-Goals

- **Goals:** make a stale or divergent `model_tiers` visible before a mis-ranked run lands, with no network call on plain `doctor`.
- **Non-Goals:** editing a policy (it is a gate file); ranking discovered models; any `--check` failure from these warnings.

## Decisions

### D1. Where the reference table comes from

- **A (recommended): embed a copy** of ateam's `model_tiers` as `internal/bootstrap/reference-tiers.json`, with a unit test that fails when it differs from `.agents/review-policy.json`. Cost: one file and one test. Blast radius: bootstrap only. Forecloses nothing. The reference is only as fresh as the pinned binary, which is why D4 exists.
- **B: fetch ateam `main`'s policy** over the network. It is always fresh, but it breaks the offline rule for plain doctor.
- **C: no reference,** layers 2 and 3 only. That misses the semengine case: `gpt-6-sol` was listed, just in the wrong tier.
- **Adopter seam:** a repository that deliberately ranks a model differently gets a standing warning. If nothing is done, the warning repeats on every run; it never fails. See the first Open Question.

### D2. Severity

- **A (recommended): warnings only,** as `CheckDeprecatedPolicyKeys` already does.
- **B: violations under `--check`.** Every adopter's `task verify` would go red the day ateam re-tiers a model. That turns a data change upstream into a CI outage downstream.

### D3. Host-config models (offline)

- **A (recommended):** read a top-level `model` from user and project Claude `settings.json`, `model:` frontmatter in `.claude/agents/*.md`, top-level `model` and each `[profiles.*].model` in Codex `config.toml` (user and project), and the Gemini settings model. Skip `inherit` and empty values. Warn on each model that `Policy.tier` cannot rank, naming the file. Cost: about 80 lines. Each file is optional, and a missing one reads as "not checked".
- **B: project files only.** Smaller, but it misses the user-level Codex config, where a judge model is usually set.
- **Premise to verify at implementation:** the Gemini settings key for the model. I have not opened a Gemini settings file in this session.

### D4. `--models`: live provider lists

- **A (recommended):** for each provider with a key (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY` or `GOOGLE_API_KEY`), GET its model-list endpoint with a 10 s timeout. Cache only `{provider, ids, fetched_at}` in `.ateam/models.json` for 24 h. The key is never written or printed. It produces two warnings:
  - *Unlisted family member:* a served ID whose stem matches a listed entry's stem but is itself unlisted. The stem is the ID lowercased, with digit, dot and date runs removed, so `gpt-6.2-astra` matches `gpt-6-astra`.
  - *Retired:* a listed entry that contains a digit and that the provider does not serve. Aliases such as `opus` are skipped.
- **B: no cache.** Every `--models` run costs three calls and fails offline.
- **C: stem matching off,** with every served ID reported. OpenAI's list includes embedding, audio and image models, so the useful warning gets buried.
- **Adopter seam:** without keys, `--models` reports "not checked: no key" for each provider and still runs the PR scan.

### D5. `--models`: recent PR lines

- **A (recommended):** read the bodies of the last 20 merged PRs through the existing forge client. Parse them with `review.Implementers` and the same reviewed-by parsing the gate uses, and warn on each unranked run. This is how a model already in use shows up even when no config names it.
- **B: skip.** Layers 1, 3 and host configs cover tables and configs, but not a run named only in a PR body.

## Risks / Trade-offs

- Codex on a ChatGPT subscription may serve models the OpenAI API list omits, so a *Retired* warning on a Codex-only ID can be a false alarm. The warning names the endpoint it checked.
- Stem matching can pair unrelated IDs that share a word. These are warnings only, and each one names both IDs.
- ateam's own table is stale today. The first `--models` run on ateam will warn, and that output feeds the separate gate PR.

## Migration Plan

None. `.ateam/models.json` is a new, gitignored cache, and doctor's JSON report gains a `model_tiers` status field and extra warnings.

## Open Questions

- **Owner ruling:** should a repository be able to silence a deliberate tier disagreement? Recommended: no, for now. Add an `accepted_tier_differences` list to the policy only if an adopter asks, because that would be a gate-file schema change.
