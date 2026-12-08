# Tasks: ts-resolution-350

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D3: replace `createRequire(<root>/ui/package.json)('typescript')` (premise `internal/testspec/vitest.mjs:13,125`) with a lookup of `<dir>/node_modules/typescript` from each test file's directory up to the root, loaded once per install; outside-root locations, `NODE_PATH` and global folders are never consulted; a symlinked `node_modules` inside the root is used as written. Accept: root-package, `ui/`-package, workspace-root and workspace-member trees scan with no `ui/` copy; a tree whose only `typescript` sits above the root exits 2; mutation widening the walk past the root gives `detection`.
- [ ] 2.2 Missing TypeScript and Node: a file with no reachable `typescript` exits 2 naming its nearest `package.json` directory (`.` at the root) and `npm ci` there (premise `check.go:146-154`); no `node` on PATH exits 2 with "node is not on PATH". Accept: literal messages asserted; mutation naming the wrong directory gives `detection`.
- [ ] 2.3 D4: add `mjs cjs mts cts` to the discovered extensions (premise `check.go:113`). Accept: an uncited `x.test.mts` and `x.spec.cjs` are reported; mutation dropping one gives `detection`.
- [ ] 2.4 Wording: spec delta, `docs/test-attribution.md:18`, `docs/adoption.md:111`, `internal/bootstrap/templates.go:330`; generated-check decision recorded; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/test-attribution/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
