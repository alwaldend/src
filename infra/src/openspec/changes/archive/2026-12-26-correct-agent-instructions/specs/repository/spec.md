## ADDED Requirements

### Requirement: Apply task authority across procedures

The applicable [agent policy](../../../../../../../../AGENTS.md) SHALL govern
conflicting skill steps. Agents MUST retain the user's scope across reviews,
interruptions and recovery.

#### Scenario: Review a candidate different from the checkout

- **WHEN** a skill would include local edits in a committed review
- **THEN** the reviewer uses the requested commit endpoints and inspects
  callers and tests at the candidate revision
- **AND** a standalone review only reports findings

#### Scenario: Find a coverage gap during implementation

- **WHEN** a newly discovered defect needs test coverage
- **THEN** reproduce it before correcting it and verify the corrected behavior

#### Scenario: Resume after a blocked step

- **WHEN** prerequisites fail or the candidate changes
- **THEN** preserve work, recheck affected evidence and continue independent
  authorized steps
- **AND** report outstanding verification and withhold publication while a
  required gate is blocked
