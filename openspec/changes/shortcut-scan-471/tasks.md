# Tasks: shortcut-scan-471

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: in `scanFileShortcuts` call `scanner.Buffer` with a maximum of `len(data)+1` (premise: `internal/state/shortcut.go:111` uses the default 64 KB `bufio.Scanner`); in `ScanShortcuts` append `found` even when `scanFileShortcuts` returns an error (premise: `shortcut.go:87-90`). Accept: a file with a 70 KB line followed by a shortcut reports that shortcut at its literal line number; mutation removing the `Buffer` call gives `detection`.
- [ ] 2.2 D2 (a): skip `build`, `bin`, `docs`, `vendor`, `benchmarks` only when the directory's parent is the scan root (premise: `shortcut.go:24-49`, matched by name at `:73`). Accept: shortcuts under `internal/build/`, `crate/src/bin/`, `pkg/docs/`, `pkg/vendor/`, `pkg/benchmarks/` are reported and the same names at the root are not; nested `target/`, `node_modules/`, `dist/` stay skipped; mutation matching root-only names at any depth gives `detection`. Generated checks: not used; the rule is one membership test plus a parent-equals-root comparison, covered by each root-only name at both depths and an any-depth name nested.
- [ ] 2.3 `docs/adoption.md` `ateam state debt` row and Rust paragraph; spec delta; `task verify`, `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
