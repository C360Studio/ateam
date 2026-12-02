## ADDED Requirements

### Requirement: Invariant scope after a rejecting review
After a `REQUEST CHANGES` record and before the next round, the developer contract SHALL require the author to post one pull request comment naming, per blocking finding, its invariant, every other path that must hold it with what was checked there, and each path's test. The reviewer contract SHALL require a finding that is one instance of a class to name its invariant and the sibling paths checked and unchecked, and from round two each finding confirmed closed on every path that note lists.

#### Scenario: Generated contracts carry the rule
- **WHEN** `ateam init` writes the developer and reviewer contracts
- **THEN** the developer contract asks for the invariant note before the next round and the reviewer contract asks the record to name the invariant and the sibling paths checked and unchecked

#### Scenario: Sibling path missed by the note
- **WHEN** a later-round reviewer finds the invariant of a prior finding broken on a path the author's note did not list
- **THEN** the reviewer contract treats that prior finding as still open rather than as a new finding
