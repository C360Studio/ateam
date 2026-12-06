# Design: template-source-619

## Context

Read at `origin/main` cc17243 (this worktree's base), all opened in this session:

- `internal/bootstrap/templates.go:757` `defaultTemplateFiles()` maps output paths to strings.
  - Five contracts: `architectContract` `:366`, `coordinatorContract` `:376`, `judgeContract` `:390`, and in `review.go`, `developerContract` `:17` and `reviewerContract = reviewerContractBody + reviewerRecordPRComment` `:42-74`.
  - Skills: `canonicalSkillBodies` `:409` holds eight bodies.
  - T3 card: `t3CardHTML` `:819`.
- `review.go` `reviewerContractFor`: under `review_record: aip` it returns `reviewerContractBody + reviewerRecordAIP` (`reviewrecord.go:51`). `templateFiles` (`reviewrecord.go:70-100`) swaps rows only in `AGENTS.md`, the rules index and the protocol.
- `ateam init` into an empty directory writes 22 files byte-identical to this repository: the five contracts; the `coordinate`, `design`, `handoff`, `pickup`, `prepare` and `review-pr` skills; `t3-card.html`; `CLAUDE.md`; `openspec/changes/.gitkeep`; and eight JSON/TOML configs. `ponytail`, `preflight`, `AGENTS.md`, the protocol, the index and `.agents/README.md` differ.
- The embeddable constants are 68,306 bytes of Go (measured span by span).
- Copy-equality checks (shipped == repo):
  - `coordinator_test.go:36` (`TestInitShipsCoordinatorAsCanonical`) and `:90` (`TestInitShipsJudgeContract`);
  - `next_skill_test.go:68` (`TestInitShipsHandoffPickupAndAgentsGates`);
  - `parity_test.go:125`, `:150` (`TestInitRepoAndParitySensitivity`);
  - `prepare_test.go:34` (`TestInitShipsPrepareAsCanonical`).

  `parity_test.go:179` compares only the Close-row line of non-embedded files and stays.
- `go:embed` reads only files in the package's directory tree, so `internal/bootstrap` cannot embed `.agents/`. The v0.4.14 module zip (local module cache) contains `.agents/contracts/*.md`, so `go install …@tag` builds would embed them too.

## Goals / Non-Goals

- **Goals:** one edited copy of each instruction file init ships unchanged; identical init output; no new dependency or generator.
- **Non-Goals:** files that differ between repository and template; configs (D2); shipping `docs/`.

## Decisions

**D1. Mechanism.**
- **(a) Recommended.** A root package `ateam` (`templates.go`) with `//go:embed` naming each file explicitly. Hidden directories need explicit names. It exports one `embed.FS`, and `internal/bootstrap` reads it at package init into the same string variables. A missing file fails the build. Cost: one exported package and `ReadFile` panics guarded by build-time embedding. Blast radius: init only.
- (b) `go generate` copying the files into `internal/bootstrap/templates/`. This keeps two copies and needs a staleness test, so it forecloses nothing but solves nothing.
- (c) Symlinks from the repository into `internal/bootstrap`. Windows checkouts without symlink support break, and a `--force` init replaces a symlinked file rather than writing through it (harness scenario *Forced init replaces a symlinked file instead of writing through it*, `spec.md:434`), so a link is not a stable source.

*Adopter seam:* none in their repository; init writes the same bytes. A Go program importing `github.com/c360studio/ateam` sees one new exported variable, documented as internal.

**D2. Scope.**
- **(a) Recommended.** The twelve instruction files.
- (b) All 22. This also ties this repository's `.claude/settings.json`, `.codex/*`, `.gemini/settings.json`, `.mcp.json` and `.agents/hooks.json` to what adopters receive, so a local hook or MCP change here would ship. It saves about 3 KB more.

The AIP reviewer contract stays derived: `strings.TrimSuffix(embedded, reviewerRecordPRComment) + reviewerRecordAIP`, with `reviewerRecordPRComment` kept as a constant. A test fails if the embedded contract no longer ends with it.

**D3. Tests.**
- **(a) Recommended.** Remove only the equality comparisons listed in Context, for the embedded paths, and keep every `strings.Contains` instruction assertion in the same tests. Add `TestEmbeddedTemplatesShip`, which checks that each embedded path is a key of `defaultTemplateFiles()` and that init writes it non-empty.
- (b) Keep the equality checks. They become tautologies.

*Adopter seam:* none.

## Risks / Trade-offs

- **#670** adds the `cleanup` skill to `templates.go`. This change lands after it and folds `cleanup` in if identical. The merge needs care because both PRs edit the same map.
- **A future repository-only edit** to an embedded file now ships to adopters on the next release. That is the point, and review sees the diff.
- **A non-Go build** of the module that strips dotfiles would fail at compile time, not silently.

## Migration Plan

One PR. Verify by diffing `ateam init` output from base and head binaries, default and `aip` policies. Rollback is a revert.

## Open Questions

None. D1-D3 carry recommendations for the owner.
