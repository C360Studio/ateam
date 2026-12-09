# Design: review-prefix-clean-721

## Context

Opened in this session at `origin/main` 96343b6:

- `cmd/ateam/reviewlaunch.go:571-573`: `notifyCommand(host, ateam)` returns `"ATEAM_HOST=" + host + " " + ateam + " review notify"`; its callers are `loadReviewHost` (`:564`, the `{notify}` placeholder) and the re-review text (`rereviewText`, `:546`), which names it twice.
- `cmd/ateam/reviewlaunch.go:62-80`: `detectHost(getenv)` takes `ATEAM_HOST` first, then herdr-cli, herdr, Enjoy markers, else `cli`; it also yields the session id (`returnTo`) for herdr hosts.
- `cmd/ateam/reviewlaunch.go:580-660`: `reviewNotify` parses `--record`, `--return-to`, `--from`, `--decline` with `flag.FlagSet`, calls `detectHost`, and on `cli` with a target exits 1 naming `ATEAM_HOST` (`:639`). `loadHostManifest` (`:89-92`) rejects a host outside `hostName` (`:53`), the trust check on a name that becomes a file path.
- `internal/review/gatecmd/gatecmd.go:27`: `Usage = "usage: ateam review gate [--awaiting] [PR]"`; `parseArgs` (`:37-53`) is hand-rolled and refuses any other flag (#468 D3); `Run` (`:58-104`) passes `requiredChecks(os.Getenv("ATEAM_REQUIRED_CHECKS"))` (`:103`, splitter at `:136-146`) as `GateOptions.Checks`; empty means the forge's aggregate (`internal/review/gate.go:56-59`).
- `.github/workflows/merge-check.yml:109`, `.gitea/workflows/merge-check.yml:108`: set `ATEAM_REQUIRED_CHECKS`; pinned by `internal/bootstrap/mergecheck_test.go:1195`.
- `openspec/specs/model-review/spec.md:533-560`: Requirement *Reviewer notify commands name the host* pins the `ATEAM_HOST=<host>` prefix in three scenarios.
- Docs: `docs/hosts.md:55` (`{notify}` expansion), `docs/adoption.md:256` (gate usage), `:261` (more required checks), `:328` (`ateam_command`).
- `openspec/specs/harness/spec.md:2363`: `required_checks` in the review policy is rejected as the removed pre-v0.5.0 alias of `reviewer_checks` (#347).

## Goals / Non-Goals

**Goals:** both commands ateam prints or requires can start with the ateam command itself, so prefix auto-approval matches them.

**Non-Goals:** a committed policy field; changing CI workflows; removing either variable; `--host` on `review request`.

## Decisions

### D1: notify host as a flag (recommended: A)

- **A (recommended):** `review notify --host <host>`; precedence `--host` > `ATEAM_HOST` > detection. `notifyCommand` returns `<ateam> review notify --host <host>`. The `--host` value goes through `hostName` before use; the herdr session id still comes from the environment, so `--host herdr` inside an hc terminal behaves like `ATEAM_HOST=herdr`. Cost: one flag, one precedence branch, three spec scenarios rewritten. Forecloses nothing.
- **B:** keep the env prefix and tell adopters to allow `ATEAM_HOST=* ateam *`. Cost: none in code; but Claude Code and agy match on the first word, so it does not fix the reported case.

**Adopter seam:** a reviewer's finish line now reads `ateam review notify --host herdr --record …`. Hand-written scripts using `ATEAM_HOST=` keep working. Doing nothing: nothing breaks, provided requester and reviewer run the same ateam (D4).

### D2: required checks as a flag, not a policy field (recommended: A)

- **A (recommended):** `review gate --required-checks <comma list>` (also `--required-checks=<list>`), same splitting as the variable; precedence flag > `ATEAM_REQUIRED_CHECKS` > forge default. `task merge:check -- --required-checks "CI Status Check" 12` passes it through. Cost: `parseArgs` gains one value flag; `Usage` changes. Forecloses nothing: a policy field can be added later.
- **B:** a policy field in `.agents/review-policy.json` (it cannot be named `required_checks`, which #347 made an error; e.g. `gate_checks`). Cost: schema, `ParsePolicy`, doctor validation, and `Run` reading the policy before forge reads; a second source of the list beside CI's env, which can disagree. Benefit: `ateam review gate <pr>` with no extras. More mechanism under the feature freeze for a case one flag covers.
- **C:** both A and B. Highest cost; postpone B until an adopter asks for it.

**Adopter seam:** a repository whose check is not `Required` writes the flag in its own task or script instead of the variable. CI workflows built from the base binary keep the variable: a new flag wired in `merge-check.yml` would fail that PR's own `Merge check`, since CI builds `ateam` from the base. Doing nothing: the variable still works.

### D3: an empty flag value is a usage error (recommended: A)

- **A (recommended):** `--required-checks ""`, `--required-checks=`, a list of only commas or spaces, or a missing value exits 2 with `Usage`. Prevents a typo silently returning the gate to `Required` alone, which can be a weaker set than the repository requires.
- **B:** treat empty as unset, like the variable. Cheaper by one branch; reintroduces the silent fallback for an explicit choice.

### D4: no shim for an older reviewer binary (recommended: A)

- **A (recommended):** release note only. A reviewer running an ateam older than this change rejects `--host` as an unknown flag and its notify exits 2 with the usage line, which the reviewer sees; nothing is sent wrongly.
- **B:** keep printing `ATEAM_HOST=` too (both forms). Defeats the fix.

## Risks / Trade-offs

- Version skew (D4): visible failure, not silent; requester and reviewer normally share one binary on one machine.
- `gatecmd` is a gate file: the change waits on the owner's `gate-change-approved` at merge.

## Migration Plan

None required. Release notes name the new notify form and the reviewer upgrade (D4).

## Open Questions

None open: each decision names its recommended option, and approval accepts them unless the owner names another (owner ruling needed only to change D2 to B or C).
