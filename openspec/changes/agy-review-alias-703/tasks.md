# Tasks: agy-review-alias-703

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 (a): one helper maps `agy`/`antigravity` to `gemini`; `ParseRunSpec` (premise: `internal/review/compare.go:15` refuses them through `supportedProvider`, `internal/review/policy.go:256`) maps its provider through it, with `supportedProvider` unchanged for policy validation. Accept: a table test that `agy:`, `antigravity:`, `AGY:` parse equal to `gemini:`, compare identically under tier and band, and fail `cross_provider` against a gemini implementer; `agyx:` refused. Mutation dropping the mapping gives `detection`.
- [ ] 2.2 D1 (a): the five patterns at `internal/review/gate.go:974-982` add the aliases, and `gateAgents`, `gateGroups`, `recordAgent` map captures through the helper. Accept: in the gate tests on both forges, a `reviewed-by: agy (...)` and `reviewed-by: antigravity (...)` description and record pass where the `gemini` one does, and fail the different-agent rule against a gemini implementer exactly as `gemini` does. Mutation dropping the mapping in `gateGroups` gives `detection`.
- [ ] 2.3 `.agents/hosts/enjoy.toml` `[launch]` (premise: `{agent}` is the review name): one clause, a gemini run starts with Enjoy provider `antigravity`. Accept: `ateam review request --dry-run` under host `enjoy` for a gemini reviewer prints `antigravity`.
- [ ] 2.4 `docs/model-review.md:56`: one sentence that `agy` and `antigravity` are read as `gemini`. Spec delta in `specs/model-review/spec.md`; tests cite it.
- [ ] 2.5 `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: decided at 2.1 (the alias set is three literals; a table covers case and boundary). Gate files this change will touch: `internal/review/compare.go`, `internal/review/gate.go`, their tests, `.agents/hosts/enjoy.toml`.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/model-review/spec.md`, archive this change in a document-only commit, hand off `holding`, then ask the owner for `Gate files` approval at the live head when the coordinator releases the PR, and arm auto-merge when the coordinator says so.
