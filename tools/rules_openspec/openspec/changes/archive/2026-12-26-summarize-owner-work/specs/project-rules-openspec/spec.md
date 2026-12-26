## ADDED Requirements

### Requirement: Summarize an active change

The repository launcher SHALL provide a read-only summary of owner-local work. Without a change name it SHALL report the existing work list. Given one active change, it SHALL show its task progress, evidence filenames, artifact status and next action using the selected schema. Acceptance SHALL remain unverified.

#### Scenario: Resume planning

- **WHEN** a caller requests a summary for a partially planned change
- **THEN** the summary identifies the next ready artifact and its output, with brief guidance and a route to full instructions
- **AND** skipped artifacts are never selected for creation

#### Scenario: Resume implementation

- **WHEN** all planning artifacts exist or are skipped
- **THEN** the summary distinguishes blocked, ready and fully checked work using the apply instructions
- **AND** fully checked work points to acceptance review

#### Scenario: Invalid selection

- **WHEN** the requested name does not identify a direct active change directory for this owner
- **THEN** the launcher fails without displaying another change's summary
