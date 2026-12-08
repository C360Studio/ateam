# Tasks: adoption-fixtures-354

## 1. Approval

- [x] 1.1 Owner approved `proposal.md` and `design.md` at sha256:8977bc47b1b5 (2026-12-08), recommended options; the benchmark criterion is not applicable.

## 2. Fixtures and runner

- [ ] 2.1 `testdata/adoption/{js-root,ts-workspace,sveltekit,brownfield}/` per F1, each with `package.json`, npm lockfile, `Taskfile.yml` (#353 recipe, premise `docs/adoption.md:90-103`), `openspec/specs/` and `.fixture`-suffixed tests (premise `test-attribution/spec.md:89`). Accept: `task test:spec` at the ATeam root is unchanged; `ateam state debt` count unchanged.
- [ ] 2.2 `scripts/adoption-check.sh` per F2 and `Taskfile.yml` `adoption:check` (gate file; premise `Taskfile.yml:116-121`). Accept: passes on Node 22 and 24 locally; each negative case fails with its expected message; brownfield checksums match; no file under `testdata/adoption/` changes (checksum before and after).
- [ ] 2.3 Mutation evidence for the runner (`cp` + SHA-256): disable one negative-case assertion in the script and break one fixture behaviour without its expectation; each reported `detection`/`survivor`/`invalid`/`inconclusive`, restored and checksummed.

## 3. CI

- [ ] 3.1 Both `ci.yml` per F3 (gate files; premise `.github/workflows/ci.yml:26-94`, `.gitea/workflows/ci.yml:26-100`); `internal/bootstrap/mergecheck_test.go:977,1289-1360` learn `adoption`. Accept: `TestCIWorkflowPinned` and its sensitivity cases pass, including one that drops `adoption` from `required.needs`.
- [ ] 3.2 GitHub run at the head: `Verify`, `Adoption` and `Required` pass; a pushed-then-reverted broken board journey fails `Verify` with its trace uploaded (run ids recorded).
- [ ] 3.3 Gitea run per F4, or the unproved record and its issue.

## 4. Docs

- [ ] 4.1 `docs/adoption.md` support matrix, commands, troubleshooting, exclusions per F5; `AGENTS.md` command line. Accept: `ateam doctor --check` green; matrix cells match the runs in 3.2 and 3.3.

## 5. Close

- [ ] 5.1 PR records Node, npm, Chromium, Gitea and runner versions, run ids, the benchmark criterion as not applicable, and remaining limits; `task verify` green.
- [ ] 5.2 After the approving review record, archive this change in a document-only commit and hand off `holding`; gate-file approval asked last at the live head.
