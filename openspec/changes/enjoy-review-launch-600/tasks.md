# Tasks: enjoy-review-launch-600

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Launch sentence (premise: `.agents/hosts/enjoy.toml:13` names no place to read the skill or contract; gate file). Accept: the shipped `[launch] tool` carries the D1 A sentence with `{pr}`, `{agent}`, `{sha}` and `origin/HEAD`.
- [ ] 2.2 Doctor rule (premise: `cmd/ateam/doctorhosts.go:21` lists release-required fixes per host). Accept: a copy lacking `origin/HEAD` warns `required since v0.4.14, #600`; the shipped file does not (`cmd/ateam/doctorhosts_test.go:16`); a mutation removing the rule shows `detection`.
- [ ] 2.3 Spec delta (premise: `openspec/specs/model-review/spec.md:529` scenario *Shipped manifests*). Accept: MODIFIED Requirement with the Enjoy AND line; a cited test expands the shipped manifest and asserts it.
- [ ] 2.4 Docs (premise: `docs/adoption.md:312`). Accept: one sentence on Enjoy's starting folder and the launch line.
- [ ] 2.5 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and on the coordinator's message ask the owner for `gate-change-approved` on the live head last.
