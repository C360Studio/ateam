# Tasks: protocol-reference-619

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:c2eef6c77fe0, after a No-as-written ruling at sha256:099fadee68ae was answered (PR #675 ruling comment 7464036068).

## 2. Implementation

- [x] 2.1 D2: in `.agents/protocol.md` (premise at `origin/main` cc17243: *Adoption scope* lines 5-9, *Test-to-spec attribution* lines 68-85, *Configured route path* in § 4, and the gate-files paragraph's sentences from "That check runs on `pull_request`" to before "The approval is the owner's (#453)"), replace each passage with:
  - *Adoption scope*: the protocol's Go/Svelte gates describe this repository, adopting projects define equivalents, and the limits are in the adoption guide's *Feature and language boundaries*, linked.
  - *Test-to-spec attribution* (heading kept): every Go, Vitest and Rust test carries a `// spec:` or `//aip:verifies` citation that `task test:spec` resolves; keep citations current when requirements move or are renamed; attribution proves syntax and reference existence, not semantic coverage, which review assesses; read `docs/test-attribution.md` when adding, moving or citing tests.
  - *Configured route path*: kept as one paragraph, word for word: "When the policy declares models and routes, validate the route before implementation and revalidate against every actual implementation model after escalation; follow [model review](../docs/model-review.md) for the configured-route procedure. `ateam review check` requires a reviewer outranking every implementer and an owner exception at the ceiling." Its evidence, exception and attestation details move to `docs/model-review.md` where it does not already state them.
  - Gate files: the passage moves to the adoption guide's *The merge gate on GitHub and Gitea*, and the protocol keeps a link. The machine-read list, the label and comment, the newest comment counting, the owner-only approval and asking last all stay.
  Accept: section headings unchanged; `TestTaskScopedInstructionReads` and `TestGateFileListParity` pass.
- [x] 2.2 Move the removed text: the test-to-spec passage word for word into `docs/test-attribution.md`; into the adoption guide and `docs/model-review.md`, only the sentences they do not already state. List each removed sentence with its new location. Accept: none is lost.
  Ledger at `3fa78c7`:
  - *Adoption scope*, all eight sentences of its first paragraph ("ATeam is an opinionated harness…" through "…is the evidence for what works."): moved word for word to the first paragraph of `docs/adoption.md` § Feature and language boundaries. Only the Rust URL became an in-page link. The second paragraph stays in the protocol, now also linking the boundaries section.
  - *Test-to-spec attribution*, all four paragraphs and the Go example: moved word for word to `docs/test-attribution.md`, with the brownfield link rebased from `../docs/` to the same directory. The protocol restates the binding parts: every test is cited, `task test:spec` resolves the citations and fails missing, malformed or dangling ones, citations are kept current, attribution is syntax only and review assesses semantic coverage, and the reference is read when adding, moving or citing tests.
  - *Configured route path*:
    - "with `ateam review route`" → `docs/model-review.md:60`;
    - evidence bound to repository, commits and policy, and invalidated by a new head or policy → `:134`, `:138`;
    - the head-, reviewer- and policy-bound owner exception that waives superiority only, never independence, provider, evidence, checks or verdict → `:18`;
    - trusted baseline policy, authenticated authors, and candidate policy not authorizing its own waiver → `:134`;
    - attestations, not proof of runtime identity or a separate human owner → `:136`;
    - "See model review…" → the link in the kept sentence.

    The kept paragraph is the judge's wording, word for word.
  - Gate files, the seven sentences from "That check runs on `pull_request`" up to the approval:
    - `pull_request`, not `pull_request_target` (#360, 2026-12-02); running from the PR's own tree; judged by its edited copy, with review as the control; fail-closed on its name, including the Gitea context and the delete-or-rename case: already in the `docs/adoption.md` merge-gate table, *Gate files* row (both columns).
    - Reading the PR state through the API; a same-name job passing itself; `Merge check` building from the base commit: added to that row.

    The protocol keeps a link to that section.
- [x] 2.3 D3: `wording_test.go` checks the `__pycache__` sentence in the generated protocol and in the repository's `docs/adoption.md`. Accept: the test fails if the quoting is removed from either file (mutation, cp + SHA-256).
  Mutations, each `detection`:
  - unquoting `__pycache__` in `docs/adoption.md` (cp + SHA-256, hash `6201574b…` unchanged after restoring) fails with "repository docs/adoption.md lacks";
  - unquoting it in `defaultProtocolMD` (`task mutate:check` overlay on `internal/bootstrap/templates.go`) fails with "generated .agents/protocol.md lacks".
- [x] 2.4 `task verify` and `ateam doctor --check` green; byte counts and each role's required reads recorded here. Gate files: this change will touch none.
  Evidence at `3fa78c7`: `task verify` exit 0 on a clean tree; `ateam doctor --check` (`go run ./cmd/ateam`) exit 0. Every relative link and anchor in `README.md`, `docs/*.md` and the protocol resolves (script check).
  Bytes:
  - `.agents/protocol.md` 30,486 -> 24,781 (−5,705): *Adoption scope* 1,166 -> 365, *Test-to-spec attribution* 4,072 -> 627, § 4 9,486 -> 8,027, other sections unchanged;
  - `docs/test-attribution.md` 0 -> 4,231;
  - `docs/adoption.md` 51,234 -> 52,452;
  - `README.md` 14,469 -> 14,641.

  Required reads of the protocol:
  - developer and reviewer (§ 1-3, *Test-to-spec attribution*, § 4): 29,077 -> 24,173 (−4,904);
  - preflight (*Test-to-spec attribution* with § 2 step 4 and § 3): −3,445;
  - coordinator (§ 1, § 2, § 4): −1,459;
  - architect (§ 1, § 2 step 1): unchanged.

  The judge contract and the review-pr skill name no protocol read.

## 3. Close

- [x] 3.1 After the approving review record (codex APPROVE at `f71ae69`, https://github.com/C360Studio/ateam/pull/675#issuecomment-7464568777): archive this change in a document-only commit (stage the tick before committing), hand off `holding`, and arm auto-merge when the coordinator says so.
