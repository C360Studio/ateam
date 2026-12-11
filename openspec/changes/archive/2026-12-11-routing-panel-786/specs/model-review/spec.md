## MODIFIED Requirements

### Requirement: Read-only dashboard model routing

The authenticated dashboard API SHALL expose configured developer and reviewer model IDs, providers and reasoning efforts separately from model strength, Ponytail discipline mode, runtime identity and PR approval. It SHALL also expose the live merge gate a policy's tiers declare. The UI SHALL render live, eligible, blocked, unconfigured (policy file absent), invalid and unavailable states with textual reasons.

#### Scenario: Safe routing reads

- **WHEN** routing is read or refreshed
- **THEN** Blocked routes SHALL retain configured identities; missing, unreadable or malformed policy SHALL never imply eligibility. Reads SHALL be bounded to 1 MiB and confined to regular policy files within the selected repository. Routing reads SHALL NOT mutate policy or launch models. Responses SHALL prohibit caching and re-read policy on refresh.

#### Scenario: Configured eligible and blocked routes

- **WHEN** the selected repository contains a valid review policy with configured routes
- **THEN** API and UI display exact developer/reviewer model, provider and effort, with eligibility determined by the existing policy validator and a reason when blocked

#### Scenario: Tiers-only policy shows the live gate

- **WHEN** the selected repository's valid policy declares model tiers and no routes
- **THEN** API and UI report `live` with each tier's models and the effective values of `cross_provider`, `hold_my_beer` and `review_launch` (omitted switches are off and omitted `review_launch` is manual), state "Routes are optional. This policy configures none.", and do not report unconfigured or present a route as eligible
- **AND** a valid policy that declares routes and tiers reports its route status as above together with the same live-gate summary

#### Scenario: Absent or unusable policy

- **WHEN** policy is absent, malformed, oversized, unreadable or not a regular confined file
- **THEN** the routing summary reports unconfigured, invalid or unavailable as appropriate without failing the rest of the dashboard or presenting routes as eligible

#### Scenario: Authenticated fresh display

- **WHEN** a client requests routing or refreshes the dashboard after policy changes
- **THEN** existing read authentication applies, mutation methods are rejected, and the latest non-cacheable summary is returned without changing the policy

#### Scenario: Honest rendering

- **WHEN** the panel receives routing metadata or no metadata from an older server
- **THEN** it displays escaped exact identities and arbitrary effort strings, or unavailable for absent metadata, and explains that configuration is neither runtime identity nor PR approval and effort is separate from strength and Ponytail mode

### Requirement: Model tiers and effort bands policy

ATeam SHALL accept a governing policy that declares `model_tiers` (`frontier`, `workhorse`, `light`, each a list of `claude:`, `codex:` or `gemini:` model names) and `effort_bands` (for each of `claude`, `codex` and `gemini`, native effort values listed under `low`, `mid` and `high`) per ADR 0002. Tier entries SHALL be unique across tiers and name a supported provider. Each provider SHALL map at least one effort value, and no value SHALL appear twice for one provider.

#### Scenario: Tiers-only policy

- **WHEN** `.agents/review-policy.json` declares only `version`, `model_tiers`, `effort_bands` and `cross_provider`
- **THEN** the policy parses, `ateam doctor --check` reports no review violations, and `ateam review route` exits non-zero stating that the policy declares model tiers only
- **AND** the policy configures no routes: `review route` and `review check` fail closed naming the missing routes, setup and doctor install and expect no route cards, and the dashboard reports the live gate (`live`), not `unconfigured`

#### Scenario: Malformed tiers

- **WHEN** a tier entry lacks a supported provider prefix, appears in two tiers, a provider maps no effort values, an effort value repeats for one provider, or routes, owners, review authors or required checks appear without models
- **THEN** the policy is rejected
