# Design: cross-repo-blocker-784

Written by a round-limit read (`.agents/contracts/architect.md:9-11`) after the fourth `Verdict: REQUEST CHANGES` on PR #790 (comments 7627898641, 7628153970, 7628547859, 7628886065). This file moves the change to the `design` track. It lays out options and rules on nothing; the owner rules.

Architect: claude (claude-fable-5-2, high). Implementer: claude (opus, medium). Reviewer and judge: codex (gpt-6.2-astra, medium).

## Context

Head is 58e2254, base 9a54a5c. Lines are at head unless marked.

- `internal/state/next.go:63-65`: a `Depends on:` entry is `#n`, `<owner>/<repo>#n` or an `https?://` run; base took `#n` only.
- `internal/state/next.go:108-128`: `parseDependsOn(ownURL, texts...)`. A `#n` entry adds a number. Any other entry sets `qualified` when `isIssueURL` or the exact `qualifiedRefRE` (`:64`) accepts it.
- `internal/state/next.go:130-183`: `repoRouteSegments`, `isIssueURL`, `pathSegments`, `decimal`. Their only caller is `:116`. `isIssueURL` has three branches: github.com, matched on `u.Host` (`:154-157`); the issue's own host, with its mount (`:158-162`); any other host, with a route-word list (`:163-168`).
- `internal/state/forge.go:852`: the one caller of `parseDependsOn`. It passes the card's own URL only so `isIssueURL` can read a mount.
- `internal/state/queuecheck.go:247-251`: Q2 needs no number and no flag; Q1 is skipped while the flag is set. `internal/state/next.go:352`: `next` reads `DependsOn` only.
- `internal/state/next.go:189-212`: `parseClaims` compares a URL only with the pull request's own repository. It never classifies a foreign URL, so it is no precedent for doing so.
- `internal/state/next_test.go:699` `TestIsIssueURL` and `:766` `TestIssueURLQueueOutcomes` exist only for the classifier.
- #784's reproduction and its "Our case" both use `C360Studio/semengine#956`. A URL appears only as "(and the full issue URL)" in its Ask and in the owner's narrowing comment of 2026-12-11. No reported issue uses one.
- Delta `specs/harness/spec.md:5`: no command fails on a finding. Delta `:38`: ateam does not read the other repository's issue.

Probe: one test through `mapForgeItemToCard`, `computeQueue` and `computeNext`, run on exports of base and head outside the repository. No tracked file was edited.

## Goals / Non-Goals

- Goals: #784's five issues lose their Q2; no input gives a base user a worse outcome; the contract is one a reviewer can finish checking.
- Non-goals: reading another repository (#785), scheduling on a qualified name, the board.

## Round-limit read

**1. Do the open findings share a mechanism? Yes: deciding from a URL's text alone whether it is an issue page.**

| Round | Finding | Effect |
| --- | --- | --- |
| 1 | a URL entry ended at its digits; a file URL set the flag | list cut short; Q2 hidden |
| 2 | any path before `/issues/<n>` was accepted | Q2 hidden |
| 3 | a route word rejected valid names; `Atoi` took a sign | false Q2; Q2 hidden |
| 4 | a route word rejects `sub/team/raw` on an unknown mount; `:443` skips the github.com rule | false Q2; Q2 hidden |

- No finding in any round is against the shorthand, the card boolean, the Q1 skip, the Q2 condition or `next`. Each record says those probes pass.
- The fixes alternate. Each tightening that restores Q2 for a non-issue link rejects some valid issue URL, and each loosening does the reverse.
- Two requirements keep the loop open, and the judge's round-3 ruling (comment 7628587020) kept both: a URL clears Q2 exactly as its shorthand does, and a file link ending in digits keeps Q2. On a host whose mount ateam cannot know, both cannot hold. The author's round-3 note (comment 7628731907) gives `https://h/wiki/o/raw/issues/9`, and the round-4 record asks for "an explicit ruling on that ambiguity".
- The family is larger than the two open findings. At head the probe reproduces both, and Q2 is also cleared by:
  - `https://raw.githubusercontent.com/o/r/main/issues/9`, which is a file;
  - `https://example.com/blog/2026/issues/9`;
  - `https://api.github.com/repos/o/r/issues/9`;
  - `https://github.com./sub/o/r/issues/9`, with a trailing dot on the host;
  - `https://gitea.example.test:443/o/r/x/y/issues/9` from an issue on that host, where the same URL without the port gives Q2.

**2. Is the mechanism needed? #784 does not need it, and it cannot deliver what it is defended with.**

- Need: the reported case is the shorthand (Context). The URL form is recorded scope with no reported user, so cutting it is the owner's call (`AGENTS.md`, ladder step 1).
- What it protects: one advisory finding, on an issue whose `Depends on:` line holds a pasted link that is not an issue. ateam reads nothing, so a shorthand naming a pull request or an issue that does not exist clears Q2 under every option. Shape checks remove one family of wrong links from one of two forms.
- The guarantee is not reachable: the first two probe URLs above are non-issue links that clear Q2 at head, on hosts no rule can know.
- The base: on 9a54a5c the probe gives, for every URL line, alone or before `#5`, an empty `DependsOn`, Q2 when blocked, and a `next` that does not wait. Round 1's "drops a scheduling dependency" is therefore base behaviour, measured against the approved mixed-list promise. Every "Q2 hidden" finding is a regression only because the change accepts URLs at all.

**3. What is the simplest design never worse than base? D1 (a): do not accept URLs.**

## Decisions

**D1. What a `Depends on:` line may name besides `#n` (recommended: a).**

(a) **`<owner>/<repo>#n` only.** A URL is not an entry, as on base.
- Change: the `https?://` alternative leaves `:63`; `:130-183`, the `ownURL` parameter (`:108`, `forge.go:852`), both classifier tests and the URL rows go. The delta and the two doc lines drop the URL, and the delta gains a scenario saying a URL line is reported as before this change.
- Never worse than base, by construction. Where a text has no `<owner>/<repo>#n` entry, the line pattern is base's and the parse is base's. Where it has one, every number base returned is still returned. Both are laws a generated check can hold against base's pattern as the reference model (`.agents/protocol.md:58`). They cover every URL in the four records at once.
- Cost: a net deletion. Blast radius: someone who writes a URL sees Q2, whose message already names the two accepted forms (`queuecheck.go:249`).
- Forecloses nothing. #785 can add the URL form where a read of the issue is the check that text alone lacks.

(b) **URLs on two known roots only:** github.com, and the issue's own forge at its own mount, each matched exactly. Any other host is not a blocker name, as on base.
- Change: `:130-136` and `:163-168` go.
- Never worse than base on unknown hosts. On the two roots it still needs host equivalence (hostname against host, default ports, trailing dot, userinfo), which is where round 4's second finding lives.
- Cost: that work and its tests, each a review surface. Forecloses URL-equals-shorthand for a second forge instance; the spec must say so.

(c) **Any `https?://` entry names a blocker, unclassified.** The least code that keeps URLs.
- Worse than base: every URL line on a blocked issue loses Q2, file links included. It overrules the judge's file-link criterion.

(d) **Keep the classifier and fix round 4.**
- Needs an owner ruling on which reading wins at an unknown mount, and either answer breaks one of the two requirements.
- Also needs (b)'s host work and route patterns for each forge. Cost: open-ended; the probe list above is unreported.

Adopter seam: an adopter writes `Depends on: <owner>/<repo>#n`. One who pastes a URL and does nothing keeps Q2 as today under (a), and under (b) on other hosts. Under (c) and (d) a wrong link can clear Q2 unseen.

## Risks / Trade-offs

- (a) reverses "or the full issue URL" in the approved proposal and in the owner's #784 comment. A user who expected it gets a finding that tells them the form to use.
- Under (a), `Depends on: <URL>, #5` does not wait on #5, exactly as on base (probe). Reading a list past an unread entry would improve base, and is a separate issue if wanted.
- Rounds 1-4 were measured against "a URL equals its shorthand". Unless the delta states the URL outcome as a scenario, a fifth review can report it as a gap.

## Migration Plan

No data migration: the cached boolean (`internal/state/state.go:602`) is rebuilt at each sync and is the same under every option. The developer run sets the track to `design` in `proposal.md`, rewrites its decision bullet and adds a round-5 task with premises. The new digest then needs approval before code resumes.

## Open Questions

- **Owner ruling: is the URL form cut from #784?** Recommended: yes, D1 (a). The cost of keeping it is (b). In plain words for the proposal bullet: a blocker in another repository is written as owner, repository and number; a pasted link is not read, and the issue keeps its finding, as today.
- **Owner ruling, only under (d):** on a forge whose address layout ateam cannot know, does a link that reads both as an issue and as a file count as a blocker? Recommended: do not take (d). Under (a) and (b) the question does not arise.

## Round-limit read 2

Second read, asked by the owner after the fifth `Verdict: REQUEST CHANGES` (comment 7630712994) at 58136de, base 9a54a5c. Architect: claude (claude-fable-5-2, high, from `CLAUDE_EFFORT`). Implementer: claude (opus, medium). Reviewer and judge: codex (gpt-6.2-astra, medium). The first read was this same model, so this is a second pass, not an independent one. Options only; the owner rules. Probe: as the first read's, on exports of 9a54a5c, f081022 and 58136de and one scratch copy of head per option below, outside the repository. No tracked file was edited.

**1. Do the open findings share a mechanism? Yes: an entry is defined more than once, and the definitions disagree.**
- `internal/state/next.go:64` lets a qualified entry run to the next comma or space. `:65` and `:115` then accept only the exact form, less a trailing `.;:!?)]`. On a miss, `:118` reads on down the list. Base has no such case: there, whatever is not `#n` ends the list (9a54a5c `next.go:60`). Both record inputs reproduce: `o/r#9x, #5` gives [] on base and [5] at head; `#4, o/r#9.txt, #5` gives [4] and [4, 5].
- This is the round-1 fix, half removed. f081022 read the shorthand with one pattern (`next.go:61`), and the round-1 record found no fault in it. 83372a2 widened it along with the link entry (`next.go:63`) on the author's own reading (note 7627988335); no record asked for that. The first read cut the link half and missed this one: its change list named only the link alternative, so its claim that the parse "is base's" was not true of the design it listed.
- The check missed it the same way. L1 has to know whether a text holds a qualified entry, and asks a third definition, a substring search (`internal/state/next_test.go:689`, `:749`), which says yes to `o/r#9x` where the parser says no. The first read worded L1 as a test on the text, and so asked for one.
- The family is wider than the record. At head the probe gives Q2 on a correct shorthand in `_Depends on: o/r#9_` and `**Depends on: o/r#9**` (base and head both read `_Depends on: #5_`), and on `o/r#9` followed by `/`, `"`, `'s`, `|`, `;#5` or a dash. It also gives [4, 5] for the two lines `Depends on: o/r#9` and `Depends on: #4, o/r#9x, #5`, which no text-level L1 covers because another line does hold an entry, and [5] for `o/r#9., #5`, where base stops at the dot of `#4., #5`.

**2. Is the mechanism needed? No.** The wide entry was there so that a link's fragment, query or slash did not end the list (58e2254 `next.go:60-63`), and links are cut. For the shorthand it now serves only trailing punctuation, which reading an entry up to its digits already handles, as base does for `#5.`. It guards nothing either: no check on text knows the issue exists, and `docs/plan.md#3` clears Q2 under every option below (probe).

**3. What is the simplest design never worse than base? D2 (a).** D2 asks where a `<owner>/<repo>#n` entry ends. The approved proposal, delta (`specs/harness/spec.md:37`) and docs do not say.
- **(a) At its digits, as `#n` does (recommended).** `#5x` is #5 on base and at head (probe). One pattern: the `[^\s,]*` of `:64`, `:65`, the trim at `:115` and the miss case go, which leaves f081022's shorthand without the link.
  - Against base: on every probe row the numbers are base's, except where a list runs on through a qualified entry (`o/r#9, #5`), which is the approved mixed list. Generated texts agree (3.7M in 40 s, the law below).
  - For a user: `o/r#9x` and `o/r#9.txt` count as naming `o/r#9`, so that issue loses Q2, or Q1 beside a closed `#4`, where base reported it. Every emphasis and punctuation row in 1 clears Q2. Cost: a net deletion; the literal at `next_test.go:667` becomes `nil, true`. Forecloses nothing: a stricter end can come later.
- **(b) At a space, comma or end of text, after an optional `.;:!?)]`; any other token is no entry and ends its list** (the round-5 record's fix). The miss at `:118` stops the list, and `:667` becomes `nil, false`.
  - Against base: equal on every malformed token, findings included (probe; generated texts, 3.4M). Three definitions stay (`:64`, `:65`, `:115`).
  - For a user: the Q2 rows in 1 stay, each a correct shorthand still showing #784's symptom. Closing them means growing the punctuation list one review at a time, as the route-word list grew in rounds 2-4. Forecloses nothing.
- **(c) Head: skip the token and read on.** Listed only as what is being left: it schedules on numbers base never read, against L1 and the approved non-goal (`proposal.md:29`).

- **Under (a) and (b) alike.** The delta gains a scenario stating the end rule with both record inputs, or a sixth review can report the other option as a gap. L1 is stated on the result, not the text: *when no line is flagged as naming a blocker elsewhere, the numbers equal base's*. That needs no second definition, and it fails at head on the checked-in seed `Depends on: o/r#9x, #5` (probe). It does not see the two-line row, which needs literal rows or lists built from known parts. The comment at `internal/state/state.go:596-597` drops "or by URL" (the record's non-blocking finding; wording left from the cut, not this mechanism).
- **Adopter seam.** An adopter writes `Depends on: <owner>/<repo>#n` and sees the same result under (a), (b) and head. One who adds text straight after the number gets no finding under (a); under (b) they get a Q2 whose message names the form they already used.
- **Owner ruling: where does a qualified entry end?** Recommended: D2 (a). In plain words for the proposal bullet: a blocker in another repository is read up to the end of its number, as a local one already is; a bracket, emphasis mark or stray letter right after it does not stop it counting, and numbers written after such text are not read, as today. The developer run then updates `proposal.md`, the delta and `tasks.md`, and the new digest needs approval before code resumes.
