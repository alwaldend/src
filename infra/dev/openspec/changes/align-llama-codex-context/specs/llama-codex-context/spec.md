## ADDED Requirements

### Requirement: Size Codex context from the rental

The dev1 profile installer SHALL use the rental's reported active context
window and set a lower compaction threshold.

#### Scenario: Install from a ready rental

- **WHEN** the server reports a positive integer active context window
- **THEN** Codex uses that window and a compaction limit of 85 percent rounded down

#### Scenario: Wait for a long compaction request

- **WHEN** the llama provider takes more than five minutes to process a prompt
- **THEN** the isolated profile allows up to 1200000 milliseconds of stream inactivity without changing the shared Codex provider
