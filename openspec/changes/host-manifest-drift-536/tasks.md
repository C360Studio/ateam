# Tasks: host-manifest-drift-536

## 1. Approval

- [ ] 1.1 Proposal and design approved.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 `cmd/ateam/doctorhosts.go` (new): `checkHostManifests(root string) []string` lists `.agents/hosts/*.toml` (as `hostManifestList`, `cmd/ateam/reviewlaunch.go:642`), loads each with `loadHostManifest` (`:93`), and applies rules R1–R5 from `design.md` D1; a load error is one warning carrying its fixed text. Accept: a table test (`cmd/ateam/doctorhosts_test.go`) with the v0.4.3 and v0.4.11 `herdr.toml` text and literal expected warnings, a manifest with a local edit that keeps every token (no warning), a malformed file (fixed text only), and the four shipped `.agents/hosts/*.toml` (no warning); `task mutate:check` reports `detection` for each of R1–R5 removed in turn.
- [ ] 2.2 `cmd/ateam/main.go:692`: append `checkHostManifests(repoRoot)` to doctor's warnings (D3: never a violation). Accept: `ateam doctor --check` on this checkout passes with no host-manifest warning.
- [ ] 2.3 Spec delta `specs/harness/spec.md`: ADDED *Doctor warns on stale host manifests*. Accept: `task spec:check`, `task test:spec` (the test cites it).
- [ ] 2.4 `docs/adoption.md:295`: one sentence that `ateam doctor` warns on the release-required fixes a manifest lacks and to compare with the shipped file at the release tag (D2). Accept: read in review.
- [ ] 2.5 Run `task verify`, `ateam doctor --check` and `ateam bench --selftest`; quote the `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit and hand off `holding`; arm auto-merge only on the coordinator's message.
