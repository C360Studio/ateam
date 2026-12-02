# Design: host-manifest-drift-536

Drafted by claude (opus, high), following the read-only design skill, from #536. Line numbers are at `9a9d871`.

## Context

- `internal/bootstrap/bootstrap.go`: `ateam init` writes no `.agents/hosts/` file (no `hosts` path in the file), so an adopter's host manifests are whatever they last copied.
- `cmd/ateam/reviewlaunch.go:34-42` `hostManifest`: `[launch]` and `[notify]`, each `command []string` or `tool string`. `:93-115` `loadHostManifest` decodes with `DisallowUnknownFields` and returns the fixed `errManifest` text (`:90`) on a bad file; `:642-653` `hostManifestList` lists `.agents/hosts/*.toml`. Both live in package `main`, the same package as `runDoctor`.
- `cmd/ateam/main.go:661` `runDoctor`; `:687-692` appends `bootstrap.Check*` warnings; `:713` codex trust warnings. Warnings never fail `--check` (`:716` comment, #416 D5).
- `.agents/hosts/herdr.toml:31`, `herdr-cli.toml:34`: current launch text holds `{notify}`, `--from`, and for codex `-a never -s workspace-write`; `herdr-cli.toml:34` also `-c check_for_update_on_startup=false`. `herdr.toml:35` notify is `["hc", "send", "{return_to}"]`; `herdr-cli.toml:38` is `["herdr", "agent", "prompt", "{return_to}"]`.
- `git show v0.4.3:.agents/hosts/herdr.toml`: herdr CLI launch, `finish with ateam review notify …`, no `--from`, codex `-m M -c model_reasoning_effort=E` only, notify `herdr agent prompt`. `v0.4.11:.agents/hosts/herdr.toml` has `{notify}`, `--from`, `-a never`, but still the herdr CLI notify.
- Release history (`git tag --contains`): `{notify}` #516 (`5b34a9e`) and codex unattended #515 (`3fa3555`) first in v0.4.11; herdr.toml → herdr app #537 (`24ea536`), herdr-cli.toml #558 (`e9b15dd`), codex update check #567 (`39fcd21`) first in v0.4.12.
- `openspec/specs/harness/spec.md:1040` *Host launch manifest*; `openspec/specs/model-review/spec.md:498` *Reviewer notify commands name the host* (its *Shipped manifests* scenario requires no bare `ateam review notify`).
- `docs/adoption.md:291` § *Optional review launch hosts*, `:295` the manifest paragraph.

## Goals / Non-Goals

**Goals:** an adopter who upgrades the binary and keeps old host manifests sees, in `ateam doctor`, each release-required fix the manifest lacks, without warnings for their own adaptations.

**Non-goals:** writing or merging manifests; a full diff (D2); fixes with no stable token.

## Decisions

**D1. How doctor decides a manifest is stale.**
- **(a) Recommended:** a fixed rule table in `cmd/ateam/doctorhosts.go`, run over every `.agents/hosts/*.toml` that `loadHostManifest` reads. Each rule names the file it applies to, the release and issue, and a substring test on the decoded `tool` text or `command` array:
  - R1 (any host, v0.4.11 #516): a launch or notify `tool` or `command` contains `ateam review notify` → "write `{notify}`".
  - R2 (`herdr`, `herdr-cli`, v0.4.11 #516): launch `tool` lacks `--from`.
  - R3 (`herdr`, `herdr-cli`, v0.4.11 #515): launch `tool` names `codex` and lacks `-a never` or `-s workspace-write`.
  - R4 (`herdr`, v0.4.12 #537 #558): notify `command` begins `herdr` → "this is a herdr CLI manifest; `herdr.toml` now means the herdr app (`hc`); move it to `herdr-cli.toml`". R2, R3 still run on it.
  - R5 (`herdr-cli`, v0.4.12 #567): launch `tool` names `codex` and lacks `check_for_update_on_startup=false`.
  A file `loadHostManifest` rejects gets one warning with its fixed error text, never the file's content. Warning form: `.agents/hosts/<host>.toml <finding> (required since <release>, #<n>); compare with the shipped .agents/hosts/<host>.toml`. Cost: ~60 lines plus a table test. Blast radius: doctor output only. Forecloses nothing: rules are data, one row per future release-required change. Local edits that keep the tokens (bbstack's effort floor, a Gemini guard) pass.
- **(b)** Embed the shipped manifests and warn on any difference. `go:embed` cannot reach `.agents/` from `cmd/ateam`, so this needs a copy kept in sync by a test, and every local adaptation warns forever, which trains adopters to ignore the line.
- **(c)** Compare a version stamp written in the manifest. Existing adopter files carry none, so it misses exactly the files #536 is about.
- *Adopter seam:* nothing to configure. Doctor starts warning on the next binary; doing nothing leaves the warnings and the stale behaviour they describe. A future release that changes a manifest adds a rule row in the same PR, or adopters are back to release notes.

**D2. `doctor --hosts` diff (the issue's "would help").**
- **(a) Recommended:** skip it. Each warning names the shipped file to compare with; `docs/adoption.md` says to diff it against the file at the release tag. Cost: none.
- **(b)** Embed the shipped files (D1-b's copy) and print a unified diff under `--hosts`. Go's stdlib has no public diff, so it needs a dependency or ~100 lines of LCS, plus the synced copy. It also cannot do the three-way merge bbstack wants: the binary does not know the adopter's base release.
- *Adopter seam:* adopters merge by hand, as today, now told which file and which fixes.

**D3. Warning or violation.**
- **(a) Recommended:** warning. `--check` still passes, as with codex hook trust (`main.go:713`). A team that deliberately drops codex flags is not blocked in CI.
- **(b)** Violation: fails `ateam doctor --check` until fixed. Forces the upgrade, but a rule a team disagrees with then needs an opt-out key, which is new settings surface.
- *Adopter seam:* a warning appears in `doctor` and `doctor --check` output; CI stays green.

## Risks / Trade-offs

- Substring rules can pass a manifest that spells a token but misplaces it, or warn on one that achieves the same with other words. The rules check only tokens the shipped text has carried since its release.
- Rules key on the file name: a renamed or custom host gets R1 only.
- A future release that changes a manifest without a rule row gives no warning; the reviewer of that PR is the control.

## Migration Plan

One PR. No state or file migrates; adopters see warnings on the next binary.

## Open Questions

Ruled 2026-12-02 by judge codex (gpt-6-astra, high) at `aa4142c`, design questions only (PR #597 comment 7358938761); the proposal still awaits approval.

- **Q1 (decided): D1.** (a), the five-rule table.
- **Q2 (decided): D2.** (a), no `--hosts` diff now.
- **Q3 (decided): D3.** (a), warnings.
