# Tasks: protocol-reference-619

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D2: in `.agents/protocol.md` (premise at `origin/main` cc17243: *Adoption scope* lines 5-9, *Test-to-spec attribution* lines 68-85, *Configured route path* in § 4, and the gate-files paragraph's sentences from "That check runs on `pull_request`" to before "The approval is the owner's (#453)"), replace each passage with:
  - *Adoption scope*: the protocol's Go/Svelte gates describe this repository, adopting projects define equivalents, and the limits are in the adoption guide's *Feature and language boundaries*, linked.
  - *Test-to-spec attribution* (heading kept): every Go, Vitest and Rust test carries a `// spec:` or `//aip:verifies` citation that `task test:spec` resolves; keep citations current when requirements move or are renamed; attribution proves syntax and reference existence, not semantic coverage, which review assesses; read `docs/test-attribution.md` when adding, moving or citing tests.
  - *Configured route path*: kept as one paragraph, word for word: "When the policy declares models and routes, validate the route before implementation and revalidate against every actual implementation model after escalation; follow [model review](../docs/model-review.md) for the configured-route procedure. `ateam review check` requires a reviewer outranking every implementer and an owner exception at the ceiling." Its evidence, exception and attestation details move to `docs/model-review.md` where it does not already state them.
  - Gate files: the passage moves to the adoption guide's *The merge gate on GitHub and Gitea*, and the protocol keeps a link. The machine-read list, the label and comment, the newest comment counting, the owner-only approval and asking last all stay.
  Accept: section headings unchanged; `TestTaskScopedInstructionReads` and `TestGateFileListParity` pass.
- [ ] 2.2 Move the removed text: the test-to-spec passage word for word into `docs/test-attribution.md`; into the adoption guide and `docs/model-review.md`, only the sentences they do not already state. List each removed sentence with its new location. Accept: none is lost.
- [ ] 2.3 D3: `wording_test.go` checks the `__pycache__` sentence in the generated protocol and in the repository's `docs/adoption.md`. Accept: the test fails if the quoting is removed from either file (mutation, cp + SHA-256).
- [ ] 2.4 `task verify` and `ateam doctor --check` green; byte counts and each role's required reads recorded here. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit (stage the tick before committing), hand off `holding`, and arm auto-merge when the coordinator says so.
