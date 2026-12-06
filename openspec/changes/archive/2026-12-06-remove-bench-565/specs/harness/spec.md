## REMOVED Requirements

### Requirement: Accurate lab positioning and adoption boundaries
**Reason**: #565 retires the "lab" identity and the benchmark self-test; its replacement below keeps the two adoption scenarios unchanged and replaces the benchmark one.
**Migration**: Cite *Accurate positioning and adoption boundaries* instead.

## ADDED Requirements

### Requirement: Accurate positioning and adoption boundaries

The README and adoption documentation SHALL identify ATeam as an opinionated harness primarily grounded in Go development, and SHALL NOT present it as an experimentation lab that measures harness effects. They SHALL distinguish language-independent coordination mechanisms from Go-specific tooling, project-owned verification tasks, and unvalidated language support. Relevant generated instructions SHALL reflect the same limitations.

#### Scenario: Adopting in a non-Go repository

- **WHEN** a reader evaluates ATeam for a non-Go project
- **THEN** the documentation explains that initialization does not detect or adapt to the project language, mutation tooling requires non-test Go source, shortcut scanning uses an explicit extension allowlist, and the project must supply its own Taskfile and verification commands

#### Scenario: Adopting in a Rust repository

- **WHEN** a reader adopts ATeam in a Cargo repository
- **THEN** the adoption guide names what works unchanged, the Rust debt-scan and test-attribution support, `cargo-mutants` as the mutation recipe with its outcome mapping, the excluded-crate worktree fix, and a `task verify` example, and generated instructions label Go-only tools as examples

#### Scenario: Interpreting discipline claims

- **WHEN** a reader evaluates Ponytail modes
- **THEN** the documentation distinguishes injected agent guidance from enforced behavior, and names use across adopting repositories, not a built-in measurement, as the evidence for what works

#### Scenario: No benchmark gate in generated instructions

- **WHEN** `ateam init` writes `AGENTS.md`, `.agents/rules-index.md` and `.agents/protocol.md`
- **THEN** no Definition of Done step, rule row or command names `ateam bench`, and `ateam init` adds no `benchmarks/runs/` line to `.gitignore`
