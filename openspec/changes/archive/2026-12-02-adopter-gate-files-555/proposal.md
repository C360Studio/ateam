# Proposal: adopter-gate-files-555
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:92e5b3f44234

## Track

`quick`: it adds no Requirement (it extends the scenario *Developer handoffs surface what the owner must see* under *Optional coordinator role*), touches one capability (`harness`), adds no exported surface (two sentences of shipped text change; no command, flag, file or check is added), and touches no gate file, boot path or durability path. Choosing D1-c instead puts it on the `design` track.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A repository without ateam's gate-files script has no gate files** (recommended, D1-a). Its developer runs stop looking for a `Gate files` check, stop asking you for a `gate-change-approved` comment and label nothing reads, and write in the handoff that the script is absent at the commit they name. What its review policy and CI may change is then guarded by ordinary review and your proposal approval, as today, but no run pretends a mechanical gate exists.
  - D1-b: keep the owner approval by hand, with the gate files listed in the repository's own protocol. Runs ask you for the same comment and label, but no check reads them, so they bind nothing (what SemEngine PR #829 improvised).
  - D1-c: `ateam init` installs the script and both workflows with a configurable list, and `ateam doctor` warns when they are missing. This reverses the adoption guide's "do not copy ateam's workflows" and is a `design` change of its own.
- **D2. The adoption guide's *Gate files* row says the check is ateam's own**, and that an adopter wanting one adapts `scripts/gate-files.sh`'s list and makes `Gate files` a required check, instead of describing `gate-files.yml` as if every adopter has it.

## Why

#555: the shipped developer contract points at "protocol § 4 *Gate files*" and tells a run to quote "the line `scripts/gate-files.sh <pr>` printed", but the shipped protocol has no such section and `ateam init` installs no such script or check. In SemEngine PR #829 the developer substituted a hand-filtered `git diff`, decided by hand which files counted, and applied a label no check read.

## What Changes

1. Shipped protocol § 4 (`protocolTemplate`, `internal/bootstrap/templates.go`): one *Gate files* paragraph defining a gate file as a path the repository's `scripts/gate-files.sh` matches, behind a required `Gate files` check, and saying a repository without the script has none.
2. Developer contract, both copies (`.agents/contracts/developer.md:19`, `developerContract` in `internal/bootstrap/review.go`): quote the script's line, or, where the repository has no `scripts/gate-files.sh`, say so and name the commit.
3. `docs/adoption.md` *Gate files* row per D2.
4. Harness spec: the scenario above gains the absent-script wording, with shipped-text literals in `internal/bootstrap/coordinator_test.go`.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** `scripts/gate-files.sh` and the workflows (gate files); ateam's own protocol § 4, which already defines its list; the coordinate skill and coordinator contract, whose gate-file clauses are already conditional on a PR touching a gate file; a doctor warning (D1-c); #466, #453, #536.

## Definition of Done

- Shipped-text tests assert the new protocol paragraph and contract clause; a non-destructive mutation of each template string shows `detection`; parity keeps `.agents/contracts/developer.md` equal to its template.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
