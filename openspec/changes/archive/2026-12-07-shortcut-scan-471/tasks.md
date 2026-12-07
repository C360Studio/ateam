# Tasks: shortcut-scan-471

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:0db423a85490, D1 and D2 (a) (PR #685 ruling comment 7483336804).

## 2. Implementation

- [x] 2.1 D1: in `scanFileShortcuts` call `scanner.Buffer` with a maximum of `len(data)+1` (premise: `internal/state/shortcut.go:111` uses the default 64 KB `bufio.Scanner`); in `ScanShortcuts` append `found` even when `scanFileShortcuts` returns an error (premise: `shortcut.go:87-90`). Accept: a file with a 70 KB line followed by a shortcut reports that shortcut at its literal line number; mutation removing the `Buffer` call gives `detection`.
- [x] 2.2 D2 (a): skip `build`, `bin`, `docs`, `vendor`, `benchmarks` only when the directory's parent is the scan root (premise: `shortcut.go:24-49`, matched by name at `:73`). Accept: shortcuts under `internal/build/`, `crate/src/bin/`, `pkg/docs/`, `pkg/vendor/`, `pkg/benchmarks/` are reported and the same names at the root are not; nested `target/`, `node_modules/`, `dist/` stay skipped; mutation matching root-only names at any depth gives `detection`. Generated checks: not used; the rule is one membership test plus a parent-equals-root comparison, covered by each root-only name at both depths and an any-depth name nested.
- [x] 2.3 `docs/adoption.md` `ateam state debt` row and Rust paragraph; spec delta; `task verify`, `ateam doctor --check` green; evidence recorded here.
  Evidence at `b22faaf`: `task verify` exit 0 (after `npm ci` in `ui/`); `ateam doctor --check` exit 0 (warnings only: installed binary behind HEAD, an unranked codex model in `~/.codex/config.toml`, a stale MCP process). `ateam state debt` reports 25 shortcuts in this repository before and after. Mutations (`task mutate:check`, overlay): `scanner.Buffer` call removed → `detection` (TestScanShortcutsAfterLongLine, "want shortcuts at lines 1 and 3"); root-only names matched at any depth (`filepath.Dir(path) == cleanRoot` → `cleanRoot != ""`) → `detection` (TestScanShortcutsGenericDirsSkippedOnlyAtRoot, "pkg/benchmarks/x.py not reported"); root-only names never skipped (→ `cleanRoot == ""`) → `detection` ("got 10 files, want only the 5 nested ones"); `found` dropped on error again, buffer kept → `survivor`: with the buffer sized to an in-memory file no scan error remains reachable, so keeping `found` is unexercised; the buffer-removed mutant shows it at work (line 1 still reported). Generated checks: not used, as task 2.2 says; the long-line case is one boundary (70 KB > 64 KB default) with shortcuts on both sides.

## 3. Close

- [x] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
