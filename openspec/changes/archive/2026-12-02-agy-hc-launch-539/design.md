# Design: agy-hc-launch-539

## Context

Opened in this run at `18ba3fc`, plus `agy` 1.5.21 and `hc` on this machine:

- `.agents/hosts/herdr.toml:26` `[launch] tool`: the gemini clause is `gemini -m M (no CLI effort flag)`, and the prompt says gemini "runs at its CLI default effort rather than {effort}". `:17-23` comment explains only codex.
- `cmd/ateam/reviewlaunch.go:279-293` `launchBlockers`: one host- and provider-specific refusal, codex under herdr with untrusted hooks (`:288-292`), reached at `:244` only for a fresh launch (a same-session re-review returns at `:236`); `refuseLaunch` (`:271-276`) makes `--dry-run` only warn. `detectHost` (`:59-79`): `ATEAM_HOST` wins, so `ATEAM_HOST=cli` has no manifest and prints the launch spec with the prompt.
- `cmd/ateam/reviewlaunch_test.go:145-164` `shipped-herdr-gemini` asserts the default-effort caveat; `:1036-1086` `TestReviewRequestCodexHookTrust` is the table to mirror; `:1089-1117` `TestShippedHerdrManifestCodexFlags` cuts the codex clause at `, gemini -m M` (`:1096`) and asserts `, gemini -m M (no CLI effort flag)>` (`:1111`).
- `openspec/specs/model-review/spec.md:517-522` *Shipped manifests*, `:524-543` *Codex reviewer launch under herdr*. `docs/adoption.md:265` herdr adapter, `:306` launch paragraph.
- PR #559 spike (comment 7347803562): `agy --sandbox`, with or without `--dangerously-skip-permissions`, could not run `gh` (`~/.config/gh` denied) or `hc send` (exit 5); both runs first stopped at agy's folder-trust dialog, which hc reports as `blocked, turn 0`. #539: an interactive agy reads `~/.codex` as missing in its sandbox.
- Owner's ruling, relayed by the coordinator (t17) on 2026-12-02: "we can drop unattended agy for reviews but does that mena it can not cooridate and dev?  i need it for boxbotix work".

## Goals / Non-Goals

**Goals:** under herdr, a gemini review request fails up front with a way out, the shipped manifest says what it does, and agy developers under hc know the sandbox and trust-dialog behaviour.

**Non-goals:** agy reviewer launches; agy developer/coordinator launches (#541); hooks, lease or identity for agy (#540).

## Decisions

**D1. Gemini reviewer under herdr.** (a) *Recommended:* `launchBlockers` refuses provider `gemini` under host `herdr`: `a gemini reviewer cannot be started under herdr (#539): gemini -m M cannot pin the reasoning effort the gate ranks and agy cannot review unattended; rerun with a codex --reviewer, or print the prompt with ATEAM_HOST=cli and start the reviewer yourself`. Exit 2; `--dry-run` warns. Cost: ~3 lines and table rows. Forecloses a herdr-started gemini review until a future change proves one. (b) Keep `gemini -m M`: the record names an effort the run may not have used, and the CLI's interactive start under hc is unverified. (c) Skip gemini when choosing the default reviewer under herdr: changes the eligible order on one host, and `--reviewer gemini:…` still needs (a). *Adopter seam:* with `cross_provider` a claude implementer's default is codex, so most requests are unchanged; one naming or falling to gemini now exits 2, and `ATEAM_HOST=cli` prints the prompt with no `return_to` (the reviewer then notifies no one; the author syncs to see the record).

**D2. Manifest gemini clause.** (a) *Recommended:* delete it and the default-effort exception from `herdr.toml`; the header comment says gemini reviewers are refused (#539). The gate file is touched, so the owner's `gate-change-approved` comes last. (b) Leave `herdr.toml` unchanged: no gate file, but adopters copy a gemini recipe ateam never expands. *Adopter seam:* an adopter's copy keeps its gemini clause harmlessly, since the refusal comes before expansion.

**D3. agy notes for interactive sessions.** (a) *Recommended:* `docs/adoption.md`'s herdr section: an interactive agy session's command sandbox denies `hc`, its socket, `gh`'s config and `~/.codex`, so run those outside it or approve them when asked; agy's folder-trust dialog and its first command approval both show in hc as `blocked, turn 0`, so `hc read` before treating it as stuck. (b) Refusal text only: the spike's findings stay on the PR. *Adopter seam:* docs only.

## Risks / Trade-offs

- A gemini reviewer under herdr needs a hand start; no automatic route remains for it there.
- The refusal is per host; a gemini reviewer on Enjoy or T3 Code is unchanged and unverified.

## Migration Plan

One PR. Adopters copy the new `herdr.toml`; nothing migrates state.

## Open Questions

None. The owner ruled the agy reviewer out; D1–D3 carry recommended options ruled through the proposal approval.
