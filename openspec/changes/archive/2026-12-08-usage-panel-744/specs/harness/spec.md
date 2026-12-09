## ADDED Requirements

### Requirement: Subscription usage panel on the board

The board SHALL show a read-only Subscription usage panel from `GET /api/usage`, loaded apart from the board state and refreshed every 60 seconds while the page is visible. Per host it SHALL show the source, stability label, reading age, and per window its label, its figure as the host gave it ("left" or "used", unclamped) and its reset time. Wherever `/api/usage` gives no reading, figure, reset or reading time, it SHALL show "unknown", never 0.

#### Scenario: Readings with source, stability and age

- **WHEN** `/api/usage` reports Antigravity `ok` with a window of remaining fraction 0.62 and a reset time, and Codex `ok` with a window of used percent 120 and stability `observed format`
- **THEN** the Antigravity window reads `62% left` with its reset time, the Codex window reads `120% used` labelled `observed format`, and each host shows its source and the age of its `read_at`

#### Scenario: Unknown, never zero

- **WHEN** a host is `unknown`, or an `ok` host's window has no figure or no reset time, or the host has no `read_at`
- **THEN** the panel shows `unknown` with the host's reason, `unknown` for the figure, `reset unknown`, or `unknown age` respectively, and no `0%` appears for any missing value

#### Scenario: Usage request fails

- **WHEN** any `/api/usage` request fails or returns no host list
- **THEN** all four hosts show `unknown` with the request error and no figure from an earlier report remains
- **AND** the next successful request displays its report

#### Scenario: Refresh follows page visibility

- **WHEN** the panel is mounted and the page stays visible for 60 seconds
- **THEN** it requests `/api/usage` again
- **AND** while the page is hidden it makes no request, on becoming visible it requests at once, and after the panel is destroyed it makes none
