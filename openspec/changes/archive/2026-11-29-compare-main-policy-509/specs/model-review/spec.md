## ADDED Requirements

### Requirement: Compare and request read the default branch's policy

`ateam review compare` and `ateam review request` SHALL rank runs by `.agents/review-policy.json` as committed on the first default-branch ref that resolves (`origin/<default>`, then the local `<default>`; `<default>` from `default_branch`, else `main` then `master`), reading the checkout's file only when none resolves. They SHALL NOT fetch. Compare SHALL print the policy source.

#### Scenario: Stale branch policy

- **WHEN** compare runs in a branch checkout whose policy does not rank `codex:gpt-6.2-astra` and `origin/main`'s policy ranks it `frontier` beside the implementer
- **THEN** compare exits 0, prints `compare: policy: refs/remotes/origin/main (<12 hex>)`, and notes that the checkout's policy differs and the ruling is by `origin/main`'s

#### Scenario: No default branch

- **WHEN** no default-branch ref resolves
- **THEN** compare reads the checkout's file and prints `compare: policy: working tree`

#### Scenario: Default branch without a policy

- **WHEN** the first resolving ref has no `.agents/review-policy.json`
- **THEN** compare prints `skipped: no policy` and exits 0, whatever the checkout holds

#### Scenario: Request ranks by the default branch

- **WHEN** `review request` runs in a branch checkout with a stale policy and a reviewer that only `origin/main`'s policy ranks
- **THEN** that reviewer is eligible
