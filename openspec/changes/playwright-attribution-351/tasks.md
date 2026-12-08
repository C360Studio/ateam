# Tasks: playwright-attribution-351

## 1. Approval

- [x] 1.1 Owner approves the proposal: "Approve #351 at sha256:e2767df668a6", relayed unchanged by the coordinator (t6s) on 2026-12-08.

## 2. Implementation

- [ ] 2.1 Playwright declarations (premise `internal/testspec/vitest.mjs:32-43`, only `'vitest'` binds `it`/`test`): bind `test` from `@playwright/test` by named, aliased, default and namespace import; select `test`/`only`/`skip`/`fixme`/`fail` calls with a title and a final function argument; skip `describe`, hooks, `step`, `use`, `info`, `setTimeout`, `expect` and annotation calls; fail closed on other members. Accept: literal declaration lists for each form, nested `describe`, helper calls and source strings; mutation treating `test.skip(cond, 'reason')` as a test gives `detection`.
- [ ] 2.2 `.extend` bindings (premise `vitest.mjs:66-68`, `test.extend` errors as an unknown Vitest modifier): a `const` bound to a framework `test` with `.extend(...)` applied, chains included, counts as that framework's `test`, in the file and in one directly imported relative module (`.js` specifiers also tried as `.ts`, folder `index`), refusing paths outside the root. Accept: same-file, one-hop, chained, re-exported and Vitest cases pass with citations and fail without; mutation following a second hop gives `detection`.
- [ ] 2.3 Fail closed: any other `test`/`it` named or default import from a non-framework module records "unsupported test wrapper: <name> from <module>" at the import. Accept: `node:test`, a package, `$lib/…`, a two-hop module, a non-extend export and an outside-root path each fail with file and line; mutation dropping the record gives `detection`.
- [ ] 2.4 `--base` scoping (premise `internal/testspec/check.go:150-153`, every error record fails everywhere): the wrapper record is reported under `--base` only when its file has a changed line or is untracked. Accept: brownfield test with an untouched `node:test` file passes and with a touched one fails; mutation reporting it everywhere gives `detection`.
- [ ] 2.5 Wording: spec delta, `docs/test-attribution.md` (rules, limits, migration), `docs/adoption.md`, `docs/brownfield.md`; generated-check decision recorded; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/test-attribution/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
