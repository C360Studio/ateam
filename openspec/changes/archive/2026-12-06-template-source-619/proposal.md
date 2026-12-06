# Proposal: template-source-619
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:a67fa61700b4

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The instruction files `ateam init` copies unchanged from this repository are compiled into the binary straight from the repository's own files** (recommended). There is one copy to edit instead of two, and a contract or skill can no longer drift from what adopters get. Adopters receive the same bytes as today, offline, from a released or source-built binary. The other options generate a second copy with a script, or link the files, which Windows checkouts and init's link handling do not support.
- **D2. Only the twelve instruction files move to the single source: the five role contracts, six skills and the T3 confidence card** (recommended). The tool configuration files that also match today stay as they are, because they are small and this repository may need its own settings. The other option moves all 22 identical files.
- **D3. Only tests that check a shipped file equals the repository file are deleted, since the build now guarantees it** (recommended). Every test that checks a shipped file contains a specific instruction stays. One small test is added that each listed file is shipped. The other option keeps the equality checks, which can no longer fail.

## Why

#619, option 4 as the owner decided on 2026-12-06 (issue comment 7462923089): one source for the byte-identical repository/template files, deleting only copy-equality tests and keeping every test that asserts a specific instruction. The judge's scope ruling asks for Go's existing build facilities, not a generator or new dependency, with shipped paths, content, offline init and adopter behaviour preserved. Today about 68 KB of Go string constants in `internal/bootstrap` repeat repository files, and five tests compare them.

## What Changes

See `design.md`. In short:
1. A small package at the module root embeds the twelve repository files by explicit path.
2. `internal/bootstrap` reads them in place of its string constants.
3. The copy-equality checks go and one wiring test is added.

## Scope & Non-Goals

- **In-bounds:** `internal/bootstrap` template and review sources, the new root package, and the tests named in `design.md`.
- **Non-goals:** any change to the bytes init writes; `AGENTS.md`, `.agents/protocol.md`, `.agents/rules-index.md`, `.agents/README.md`, `ponytail`, `preflight` and the configuration files, which stay Go constants (D2); `Taskfile.yml` and every gate file.

## Track

`design`: it changes how `ateam init`, a boot path, produces its files, and adds an exported Go package.

## Definition of Done

- `ateam init` output from the base and from the head is byte-identical for every file, under the default policy and under `review_record: aip`.
- `task verify` and `ateam doctor --check` green. Go bytes and test lines before and after are reported.
