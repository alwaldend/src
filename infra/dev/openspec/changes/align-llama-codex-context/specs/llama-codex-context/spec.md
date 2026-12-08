## ADDED Requirements

### Requirement: Size Codex context from the rental

The dev1 profile installer SHALL use the rental's reported active context
window and set a lower compaction threshold.

#### Scenario: Install from a ready rental

- **WHEN** the server reports a positive integer active context window
- **THEN** Codex uses that window and a compaction limit of 85 percent rounded down
