# Proposal: agy-optin-hosts-641
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:ab760fccd3d5

## Track

`quick`: text only. It edits one skill sentence, one adoption-guide section and one scenario of the existing `harness` Requirement *Optional coordinator role*; it adds no Requirement, exported surface or gate file.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Does an agy run started through Enjoy need the opt-in?** (recommended: yes, on every host). A coordinator starts an agy developer or judge only on a machine where you set the opt-in, whether it launches agy under the herdr app or through Enjoy; without it, the agy prompt comes to you to start. The other option lets an Enjoy coordinator start agy without the opt-in, under Enjoy's own permission mode, which saves you that step but grants what Enjoy's "auto" mode grants an agy conversation, which nobody has checked.
- **D2. How the shell-profile trap is surfaced** (recommended: in words, not a new check). The adoption guide says the coordinator reads the opt-in from the environment its host started it with, not from a shell profile edited later, and how to refresh the herdr app's environment; the skill tells the coordinator to say the opt-in is unset, rather than quietly starting another agent, when it would start agy. The other option adds an `ateam doctor` warning that reads your shell profile files under herdr, which is new code during the feature freeze and makes doctor read a setting that today only the coordinator reads.

## Why

#641: an owner exported the opt-in in `~/.zshrc`; the herdr app's terminals did not see it, and the coordinator started claude in agy's place without saying why. #703's report adds that the skill sentence names no host, while `docs/adoption.md` scopes the opt-in to the herdr app and an Enjoy coordinator starts agy with `start_conversation`, not the `agy` binary.

## What Changes

1. `.agents/skills/coordinate/SKILL.md` § 2: the opt-in sentence names the hosts it covers (D1) and says to report an unset opt-in instead of starting another agent (D2).
2. `docs/adoption.md` *Unattended agy runs*: covers Enjoy (D1) and the environment trap with the herdr fix (`hc server restart --fresh` from a terminal outside herdr, then a new coordinator terminal; checked against `hc` 0.1.23's own help).
3. `internal/bootstrap/coordinator_test.go`: the pinned literals follow.
4. Spec delta: the scenario *Unattended agy runs need the owner's per-machine opt-in*.

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** a default developer provider (#704); reading `agy`/`antigravity` as gemini and Enjoy's provider name (#703); any `ateam doctor` check (D2); verifying what Enjoy's `permissionMode: "auto"` grants.

## Definition of Done

- The skill sentence and the guide name the same hosts; the bootstrap tests pin the new literals.
- `task verify` and `ateam doctor --check` green.
