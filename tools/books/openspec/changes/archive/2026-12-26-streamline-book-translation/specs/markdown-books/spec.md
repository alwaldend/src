## ADDED Requirements

### Requirement: Efficient translation handoffs

The book command SHALL provide relevant earlier usage and preserve localized author metadata when safely available. It SHALL distinguish risky speaker changes from routine conversational turns, support explicit recovery of inspected work and let bounded workers end after sampling.

#### Scenario: An entry follows a reviewed translation

- **WHEN** a new range contains a phrase with a known prior rendering
- **THEN** the translator receives bounded historical context from trusted earlier pairs
- **AND** an omitted author can inherit a matching localized credit without overwriting an explicit one

#### Scenario: Dialogue changes speaker

- **WHEN** the translation omits routine alternating speaker labels
- **THEN** the reviewer can focus on ambiguous turns and conflicting attributions
- **AND** every paragraph still requires independent reading

#### Scenario: Interrupted reading

- **WHEN** an independent reviewer resumes after seeing a range
- **THEN** the reviewer can identify the last checkpoint and any still-current displayed range
- **AND** display alone never counts as confirmation or approval

#### Scenario: The final sample succeeds

- **WHEN** a bounded translation run has current approvals and independent samples through its end
- **THEN** its waiting workers can finish before publication
- **AND** outstanding feedback or missing or stale approvals cannot signal completion
