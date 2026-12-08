# Tasks: js-recipes-353

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D7 recipe: add `docs/adoption.md` § JavaScript, TypeScript and Svelte repositories (premise `docs/adoption.md:12,37-74`): what works unchanged, npm only (workspaces included) on Node 22 and 24, pnpm/Yarn/Bun/Deno not claimed, the `verify` task calling project scripts plus the three `ateam` lines, brownfield merge steps (keep scripts, lockfile and instructions; `ateam init` without `--force` appends only missing `.gitignore` entries, `internal/bootstrap/bootstrap.go:203-241`), runtime dependencies (Node and npm for the recipe; Go-only hooks need none). Accept: no sentence claims init changes no existing file.
- [ ] 2.2 D8 mutation: the checksum, mutate, type-check, test, restore, checksum recipe for `.js`, `.ts` and `.svelte` (premise `.agents/protocol.md:55`), with a type-check or build failure reported `invalid`; the StrykerJS table verified against Stryker's current docs (link and date recorded); Svelte under Stryker not claimed. Accept: the `ateam mutate` row (`docs/adoption.md:29`) no longer says there is no JavaScript recipe.
- [ ] 2.3 Worked examples on ATeam's `ui/`: a TS logic fault in a `ui/src/lib/*.ts` function caught by its Vitest test, and a Svelte behaviour fault in `ModelRoutingPanel.svelte` caught by its render test, each with the stated correct and wrong behaviour, the independent oracle, and the generated-check decision; plus one type-breaking mutant reported `invalid`. Accept: baseline, mutant and restored runs and SHA-256 before and after recorded here.
- [ ] 2.4 Recipe runs: plain JS, TS and SvelteKit projects created in a temp folder, `ateam init`, the D7 `verify`, on Node 22 and 24. Accept: commands, versions and exit codes recorded here.
- [ ] 2.5 Generated text: `internal/bootstrap/templates.go:177,287` and `docs/adoption.md:3,20` name the JS/TS/Svelte section beside the Rust pointer; spec delta applied wording checked; `task verify` and `ateam doctor --check` green.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
