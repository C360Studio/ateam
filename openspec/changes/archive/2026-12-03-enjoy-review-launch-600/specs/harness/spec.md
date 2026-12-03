## MODIFIED Requirements

### Requirement: Doctor warns on stale host manifests
`ateam doctor` SHALL read every `.agents/hosts/*.toml` and add one warning, never a violation, for each release-required fix from its fixed rule list that a manifest lacks, naming the file, the release and the issue. A manifest that fails to parse SHALL give one warning with the parser's fixed text and none of its content. Without `.agents/hosts/`, doctor's output SHALL be unchanged.

#### Scenario: Rule list
- **WHEN** doctor checks a manifest
- **THEN** it warns on any `tool` or `command` holding `ateam review notify` instead of `{notify}`
- **AND** for `herdr` and `herdr-cli`, on a launch `tool` without `--from`, or naming `codex` without `-a never` or `-s workspace-write`
- **AND** for `herdr`, on a notify `command` beginning `herdr` (a herdr CLI manifest, now read as `herdr-cli.toml`)
- **AND** for `herdr-cli`, on a launch `tool` naming `codex` without `check_for_update_on_startup=false`
- **AND** for `enjoy`, on a launch `tool` without `origin/HEAD`, where it says to read the review-pr skill when the starting folder lacks it

#### Scenario: A v0.4.3 herdr manifest
- **WHEN** `.agents/hosts/herdr.toml` holds the v0.4.3 herdr CLI launch, which finishes with `ateam review notify`, has no `--from`, passes codex only `-m M -c model_reasoning_effort=E`, and notifies with `herdr agent prompt`
- **THEN** doctor warns that it spells out `ateam review notify`, lacks `--from`, lacks codex's `-a never` and `-s workspace-write`, and is a herdr CLI manifest to move to `herdr-cli.toml`
- **AND** `ateam doctor --check` still passes on those warnings alone

#### Scenario: Shipped manifests
- **WHEN** `.agents/hosts/` holds this repository's `enjoy.toml`, `herdr.toml`, `herdr-cli.toml` and `t3code.toml`
- **THEN** doctor adds no host-manifest warning

#### Scenario: A local adaptation keeps every required token
- **WHEN** a `herdr-cli.toml` adds its own effort floor and gemini guard to the shipped launch text and keeps `{notify}`, `--from`, `-a never`, `-s workspace-write` and `check_for_update_on_startup=false`
- **THEN** doctor adds no host-manifest warning

#### Scenario: Malformed manifest
- **WHEN** `.agents/hosts/enjoy.toml` is not valid TOML
- **THEN** doctor adds one warning naming the file with the fixed malformed-manifest text, and no line of the file
