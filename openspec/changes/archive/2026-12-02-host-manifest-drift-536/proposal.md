# Proposal: host-manifest-drift-536
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:384d5127c2bf

## Track

`design`: it adds a spec Requirement (`harness`) and adopter-visible `ateam doctor` output. One capability. No gate file: the change reads `.agents/hosts/*.toml` and never edits it. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **When a repository keeps an old copy of a host launch file, `ateam doctor` names each fix a release required that the copy lacks** (D1). Today an adopter who upgrades the binary but not those files hears nothing, and keeps a herdr launch that stops at Codex approval prompts or a reviewer notify that never comes back. Doctor checks for a short fixed list of such fixes, one line per missing fix naming the release and issue it came from, and says nothing about any other local edit, so a team's own adjustments never warn.
- **Doctor does not print a full comparison against the files ateam ships** (D2). Each warning names the shipped file and release to compare with by hand. A full comparison would mean carrying a second copy of every host file inside the binary; it can follow if adopters ask again.
- **These findings are warnings, so `ateam doctor --check` still passes** (D3). A team that deliberately differs is never blocked in CI; the cost is that a team that ignores warnings keeps the stale file.

## Why

#536: bbstack upgraded to the v0.4.11 binary with host files adapted from v0.4.3. `ateam doctor --check` reported only the version pin, nothing about `.agents/hosts/{herdr,enjoy,t3code}.toml` still spelling out `ateam review notify`, lacking `--from` on herdr, and lacking Codex's `-a never -s workspace-write`. `ateam init` never writes these files, so release notes are the only signal today. Since v0.4.12, `herdr.toml` also means the herdr app (`hc`), and the herdr CLI reads `herdr-cli.toml` (#537, #558): a v0.4.11 `herdr.toml` is now the wrong host's file.

## What Changes

1. `ateam doctor` reads every `.agents/hosts/*.toml` and adds one warning per missing release-required fix (design D1 lists the five), plus one for a file it cannot parse, in the parser's fixed text.
2. A new `harness` Requirement, *Doctor warns on stale host manifests*, with scenarios for an old manifest, the shipped manifests, and a local adaptation.
3. `docs/adoption.md` § *Optional review launch hosts* says doctor checks this, and which fixes it knows.

## Scope & Non-Goals

- **In-bounds:** `cmd/ateam/` (a doctor check beside `loadHostManifest`, its test, one line in `runDoctor`), this change's spec delta, `docs/adoption.md`.
- **Non-goals:** a `doctor --hosts` diff or an embedded copy of the shipped files (D2-b); writing or rewriting host files (`ateam init` keeps not touching them); fixes with no stable text to check (the #568 claude-argument launch); hosts other than the four shipped names, beyond the `{notify}` check; any edit to `.agents/hosts/`.

## Definition of Done

- A test feeds doctor's check the v0.4.3 and v0.4.11 `herdr.toml` text and literal expected warnings, and the four shipped manifests with none; `task mutate:check` reports `detection` with each rule removed in turn.
- `ateam doctor --check` on this checkout reports no host-manifest warning.
- `task verify`, `ateam doctor --check` and `ateam bench --selftest` green; the change is archived per the Close rule.
