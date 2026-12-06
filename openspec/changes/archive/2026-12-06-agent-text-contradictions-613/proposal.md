# Proposal: agent-text-contradictions-613
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:8b8a300aa452

## Track

`quick`: instruction text only (`AGENTS.md`, `.agents/protocol.md`, `.agents/contracts/`, `.agents/skills/` and their shipped copies in `internal/bootstrap/templates.go`). It adds no Requirement, changes no spec, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Who may write your proposal approval** (recommended: your own words, written by you or by the developer run). When you approve a proposal, you write the approval line yourself, or the developer run writes it from your own words naming the digest, given in its session or passed on unchanged by the coordinator; under hold-my-beer a judge's line stands in until you add yours. The top-level rules and protocol now say this, instead of "only the owner fills it". The other option keeps "only the owner" and removes the relay route from the developer contract and the coordinator skill, so every approval needs you in the developer's session or a commit of your own. Gate-file approval stays stricter either way: a relayed yes never counts there.
- **D2. Who starts the reviewer** (recommended: the coordinator, when there is one). A developer run a coordinator started hands off at ready-for-review and the coordinator requests the review; a developer working without a coordinator requests it itself. So one ready pull request gets one reviewer, not two. The other option has the developer always request it and the coordinator only watch.
- **D3. How the coordinator learns a handoff's reason** (recommended: the first word of the handoff goal). The developer starts its handoff goal with the same reason word it sends (`claimed`, `ready`, `blocked`, `question`, `holding`, `closed`), so when a wake-up is refused the coordinator reads the reason instead of guessing. The other option adds a reason field to `ateam state handoff`: new command surface, so the design track.

## Why

#613, from the 2026-12-03 whole-repository review: four pairs of sentences contradict each other on who approves a proposal, what a judge may edit, who requests a review and who applies `gate-change-approved`; two more leave "clean `main` merge" undefined and a handoff's reason unrecorded.

## What Changes

1. D1 in `AGENTS.md`, `.agents/rules-index.md`, protocol § 2 step 1 and the design skill, naming `Judged-by:`.
2. The judge contract's read-only sentence names the proposal edits its later paragraph requires.
3. D2 in protocol § 2 step 5 and the developer contract.
4. Protocol § 4 *Gate files*: "until the label and comment are on it", matching `AGENTS.md`.
5. Define a clean `main` merge consistently in protocol § 4, the reviewer contract and the developer contract as a merge of `main` touching none of the pull request's code files, as the gate classifies them (`internal/review/gate.go` `gateCommitAllowed`); update their shipped copies.
6. D3 in the developer contract and coordinate skill.
Each fix lands in the repository copy and its `templates.go` copy where one exists; the older sentence is deleted rather than a third added.

## Scope & Non-Goals

- **In-bounds:** the files above and any wording test that pins a changed sentence.
- **Non-goals:** code that dedupes `ateam review request`; a handoff reason flag; the harness spec scenarios' wording.

## Definition of Done

- Each pair agrees in both copies; the instruction set's net byte count does not grow (baseline at `e31001b`: 126387 bytes across `AGENTS.md`, protocol, rules index, contracts and skills; `templates.go` 106360).
- `task verify`, `ateam doctor --check` green.
