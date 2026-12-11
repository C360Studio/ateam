# Design: judge-convergence-783

Drafted by claude (opus, medium) with the design skill, in the developer run for #783. Read-only on code.

## Context

### How each role's model is chosen today

| Role | Rule | Where | Checked by |
| --- | --- | --- | --- |
| developer | the coordinator's own provider unless the owner names another; `frontier`/`mid` | `.agents/skills/coordinate/SKILL.md:38`; ADR 0003 § 2 (`docs/adr/0003-roles-and-routes.md:40`) | nothing (attestation) |
| reviewer | first `model_tiers` entry not weaker than every implementer by tier then band, skipping implementer providers while `cross_provider` is on | `internal/review/compare.go:191-226`; `cmd/ateam/reviewlaunch.go` `chooseReviewer` | merge gate |
| judge | `frontier`/`mid`; `ateam review compare` against every run it rules on; a different agent from the author while `cross_provider` is on | `.agents/contracts/coordinator.md:9`; `coordinate/SKILL.md:72`; `docs/model-review.md:165`; ADR 0003 § 2 (`:43`) | nothing afterwards (self-reported) |
| architect | `frontier`/`high`; a provider different from both implementer and reviewer when the host offers one, otherwise the same provider with a different model | `coordinate/SKILL.md:50`; `coordinator.md:7`; ADR 0003 § 2 (`:39`) | nothing; the read records the three runs (`architect.md:11`) |

### With one, two and three providers

- **One provider.** A reviewer exists only with `cross_provider` off (`compare.go:205-207` excludes the implementer's provider). The judge rule then admits the reviewer's exact model; the architect falls back to a different model.
- **Two providers, `cross_provider` on.** The reviewer is the other provider; a judge must differ from the author, so it is always the reviewer's provider and may be the reviewer's exact model. This is the #783 echo: `codex:gpt-6.2-astra` judged its own rejections 20 of 21 times on `C360Studio/semmachina`.
- **Three providers.** A third provider exists, but nothing tells the coordinator to pick it for a judge, only for an architect.

### Where the documents disagree

1. The architect has a "different from both" rule (`coordinate/SKILL.md:50`, `coordinator.md:7`); the judge at the same round limit has only "differs from the author" (`coordinator.md:9`, `model-review.md:165`). ADR 0003's catalog (`:25`, `:29`) and route table (`:39`, `:43`) state neither provider rule.
2. "Same provider with a different model" (`coordinate/SKILL.md:50`) does not say whose provider; with `cross_provider` on only the reviewer's is allowed for a judge.
3. The #786 Model routing panel (PR #795 proposal, D2) lists `cross_provider` as the gate's provider rule. It is the reviewer's rule only; the judge and architect rules are skill text the panel does not show. That is accurate for a live-gate panel and needs no change here.

### The loop and the re-review

- `cmd/ateam/reviewlaunch.go` `roundsStop` refuses a round while the rejection count exceeds the last `review-rounds-continue:` count, so every rejection past the third asks again. `coordinator.md:9` lists "a third `Verdict: REQUEST CHANGES`" for a judge without saying whether the fourth is one; in practice a judge answered every round (#783 evidence, 3..10).
- `judge.md:13` asks only whether each open finding blocks, or rules an outside read when findings share a mechanism of unshown need; `judge.md:9` asks proposal judges to "first ask whether that mechanism needs to exist".
- `coordinate/SKILL.md:74` says "request a fresh review as in step 3", while step 3 (`:48`) passes `--reviewer-session`; `--fresh` (`reviewlaunch.go:166`) is the other path. Reviewer contract `:13` scopes a later round to `<record-sha>..<head>`.

## Goals / Non-Goals

- **Goals:** the judge at a third rejection differs from both runs' models; one judged continuation per pull request; the judge asks the mechanism-cut question; the next round keeps the reviewer's session.
- **Non-Goals:** code that picks or checks a judge (`internal/review/` is a gate file); ranking a judge against the reviewer; an `.agents/ateam.json` cap setting (feature freeze, #705); proposal judging (#759 already caps it); the #786 panel.

## Decisions

**D1. Who judges a third rejection.** (a, recommended) Reuse the architect's rule: a provider different from both the implementer and the reviewer when the host offers one; otherwise a model different from both runs' models, on a provider other than the implementer's while `cross_provider` is on; otherwise stop for the owner. Text in `coordinator.md:9` and `coordinate/SKILL.md:72-74`; cost one sentence each; forecloses nothing. (b) Extend `ateam review compare` with a `--against-reviewer` and a third-provider pick, as #783 proposed: a gate-file change, new flags, and enforcement of a role ADR 0003 calls intent. **Seam:** an adopter with two providers and one frontier model on the reviewer's side now reaches an owner stop at the third rejection instead of a self-judgment; doing nothing keeps the echo.

**D2. How many judged continuations.** (a, recommended) A judge rules only at the third rejection; a fourth or later `Verdict: REQUEST CHANGES` stops for the owner, never a judge, with the same three options. Text in `coordinator.md:7,9` and the skill; no code, since `roundsStop` already stops each round. (b) Teach `roundsStop` to tell a judge's continue line from the owner's: under a shared forge login it cannot (ADR 0001). **Seam:** under hold-my-beer the owner sees at most one more stop per pull request than today's intent.

**D3. What the judge asks at a third rejection.** (a, recommended) Add the proposal judge's question to `judge.md:13`: read the records as one trajectory; when rounds argued a mechanism's details, first ask whether it needs to exist; when no binding rule, owner ruling or accepted design requires it, rule its cut with replacement wording, which the developer makes as the blocking fix. The outside read stays for a mechanism whose need the evidence does not settle. (b) The four-way menu from #783 (defer, frozen fix contract, cut, cannot decide): defer and cannot-decide already exist; the frozen contract restates the invariant note `developer.md` requires. **Seam:** a judge may now rule "cut it" where it only triaged before.

**D4. Which reviewer re-reviews.** (a, recommended) `coordinate/SKILL.md:74` requests the next round as step 3 does, with the third record's `--reviewer-session` while that session is live, so the round covers `<record-sha>..<head>` (`reviewer.md:13`). (b) Keep "fresh": a full re-audit that reopened untouched files in #783's Round 4+. **Seam:** none; the CLI already falls back to a fresh launch when the session is gone (`reviewlaunch.go:404`).

## Risks / Trade-offs

- Nothing checks the judge's provider afterwards (as today); the ruling records it (`judge.md:17`).
- D2 adds owner stops under hold-my-beer; #783's evidence says those rounds were the costly ones.

## Migration Plan

Text only; `ateam init` ships it, and adopters get it on their next `ateam init` refresh. A bootstrap pin test holds the sentences.

## Open Questions

Both were ruled by judge codex (gpt-6.2-astra, medium) under hold-my-beer, PR #796 comment 7636352394; the recommendation was taken in each.

1. **Resolved: who allows the round after an outside read.** Ruled wording: "At the third rejection, the judge that orders an outside read includes `review-rounds-continue: 3` in that ruling. The coordinator starts the architect read and waits for approval of the revised proposal before code resumes. Once the developer has made the approved changes, the coordinator requests the next review. A fourth rejection goes to the owner." The CLI accepts a request once the ruling is synced (`roundsStop`), so the coordinator must keep that order; this replaces `judge.md:13`'s "write no continue line" and `coordinate/SKILL.md:50`'s "the next review round still needs a `review-rounds-continue: <n>` line".
2. **Resolved: ADR 0003 records the provider rules.** One clause in each existing route-table row (`docs/adr/0003-roles-and-routes.md:39`, `:43`). Judge row, scoped to the third-rejection judge: a provider outside the implementer/reviewer pair when the host offers one; otherwise a model different from both runs' models, on a provider other than the implementer's while `cross_provider` is on; otherwise stop for the owner. Architect row, scoped to the round-limit read: its existing outside-read rule (`coordinate/SKILL.md:50`), a provider different from both when the host offers one, otherwise a different model.
