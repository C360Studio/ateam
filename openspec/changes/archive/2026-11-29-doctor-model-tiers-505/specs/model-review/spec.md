## ADDED Requirements

### Requirement: Doctor checks the model table

`ateam doctor` SHALL warn, never fail, when `.agents/review-policy.json` tiers disagree with ateam's reference table, omit a reference entry, or cannot rank a model named in host config. `ateam doctor --models` SHALL also check provider model lists with keys from the environment, cached 24 hours, and models on recent merged PRs. Plain `doctor` SHALL make no network call.

#### Scenario: Tier disagreement

- **WHEN** the policy lists `codex:gpt-6-sol` under `frontier` and the reference lists it under `workhorse`
- **THEN** doctor warns naming the model and both tiers, `--check` still passes, and the policy file is unchanged

#### Scenario: Unranked host-config model

- **WHEN** a Claude, Codex or Gemini settings file names a model that no tier ranks
- **THEN** doctor warns naming the model and the file, and skips `inherit` and missing files

#### Scenario: Newer family member from the provider

- **WHEN** `doctor --models` runs with a provider key, the provider serves `gpt-6.2-astra`, and the policy lists only `codex:gpt-6-astra`
- **THEN** doctor warns that `gpt-6.2-astra` is unlisted beside `gpt-6-astra`, writes the served IDs and no key to `.ateam/models.json`, and a second run within 24 hours makes no request

#### Scenario: No provider key

- **WHEN** `doctor --models` runs with no key for a provider
- **THEN** that provider is reported `not checked: no key` and the other checks still run
