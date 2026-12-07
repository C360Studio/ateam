# Proposal: shortcut-scan-471
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:0db423a85490

## Track

`quick`: no design trigger applies. The change adds scenarios to the existing `harness` Requirement *Inline shortcut inventory*, touches one capability and no gate file, adds no exported surface, and is off every boot and durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A long line no longer hides a file's shortcuts** (D1). `ateam state debt`, the session-start count and handoffs report every shortcut in a file even when the file has a line over 64 KB (a minified bundle, a long generated literal). The scanner's line limit becomes the file's own size, so no line is too long, and a file that still fails mid-scan keeps what it found. No other option is offered: the current result (all of that file's shortcuts silently dropped) is the defect.
- **`build`, `bin`, `docs`, `vendor` and `benchmarks` are skipped only at the repository root** (D2, recommended (a)). Shortcuts in `internal/build/`, a Rust crate's `src/bin/`, or a package's own `docs/` or `benchmarks/` folder start to appear in the inventory, so an adopting repository may see its shortcut count rise once. Every other skipped name (`node_modules`, `target`, `.venv`, `__pycache__`, `dist`, `.svelte-kit`, `coverage`, `testdata`, the agent folders and the rest) stays skipped at any depth, as today. Option (b): also make `dist`, `coverage`, `playwright-report` and `test-results` root-only; rejected because this repository builds its UI into `internal/web/dist`, and monorepos keep output under each package.

## Why

#471, from the 2026-11-28 whole-repository review, reproduced: one file with a 70 KB line plus a shortcut, and one shortcut under `internal/build/`, give `items=0`. `bufio.Scanner`'s default 64 KB token limit makes `scanner.Err()` fail, and `ScanShortcuts` drops `found` on any error; `skippedDirs` matches a directory's name at any depth.

## What Changes

1. `internal/state/shortcut.go`: size the scanner buffer to the file; append `found` whatever the error; split `skippedDirs` into any-depth names and root-only names.
2. `internal/state/state_test.go`: tests for both defects.
3. `docs/adoption.md`: the `ateam state debt` row and the Rust paragraph stop saying `src/bin/` is not scanned.
4. Spec delta: two scenarios on *Inline shortcut inventory*.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** the extension allowlist, `.toml`/`Dockerfile` (decided in #383), `.gitignore`-aware skipping, the shortcut syntax.

## Definition of Done

- A test per defect with literal expected values, each shown able to fail by `task mutate:check` (`detection`).
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
