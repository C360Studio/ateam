## MODIFIED Requirements

### Requirement: Inline shortcut inventory

Shortcut scanning SHALL report the source path, line, limit, and revisit trigger from supported source comment markers. `ateam state debt` SHALL warn on stderr for each shortcut whose revisit trigger is not specified.

#### Scenario: Source marker

- **WHEN** a source file contains a shortcut comment with a comma-separated revisit trigger
- **THEN** the inventory preserves its location and both fields

#### Scenario: Rust and Python sources outside build output

- **WHEN** `.rs` or `.py` files carry shortcut comments, including copies under `target`, `.venv`, or `__pycache__` directories at any depth
- **THEN** the inventory reports the source files and omits every file under those directories

#### Scenario: Rust doc comments and bracketed commas

- **WHEN** a shortcut follows `///`, `//!`, or `/// //`, or its limit contains a comma inside parentheses or brackets
- **THEN** the inventory reports it and splits the limit from the revisit trigger at the first comma outside those brackets

#### Scenario: A long line does not hide a file's shortcuts

- **WHEN** a source file has a line longer than 64 KB and a shortcut comment on a later line
- **THEN** the inventory reports that shortcut with its line number

#### Scenario: Generic directory names are skipped only at the root

- **WHEN** shortcut comments sit under `build`, `bin`, `docs`, `vendor`, or `benchmarks` directories nested below the repository root, and under directories of those names at the root
- **THEN** the inventory reports the nested ones and omits the root ones

#### Scenario: Shortcut without a revisit trigger

- **WHEN** a shortcut comment's line has no comma, so its revisit trigger reads `not specified`
- **THEN** `ateam state debt` prints one stderr warning naming its `<path>:<line>` and the `<the limit>, <when to upgrade>` form, still prints the full JSON inventory on stdout, and exits 0
