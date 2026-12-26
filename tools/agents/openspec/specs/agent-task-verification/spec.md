# agent-task-verification Specification

## Purpose

Agent verification checks the reported symptom in the component that controls
the behavior.

## Requirements

### Requirement: Verify the reported symptom

Agent procedures SHALL check the specific property under revision through
the component that owns it.

#### Scenario: Select the owner of a service setting

- **WHEN** a comparable service already runs on another host
- **THEN** the agent traces the sibling playbook into its roles and checks which role consumes the setting

#### Scenario: Correct the initial presentation of a job log

- **WHEN** a user reports expanded diagnostics in a Forgejo job
- **THEN** the agent checks the candidate's rendered job or records that only the emitted markers were verified

#### Scenario: Correct a movement at a loop boundary

- **WHEN** a user reports unexpected movement at a loop boundary
- **THEN** the agent inspects the motion across that transition at output speed

#### Scenario: Conditional request for an existing capability

- **WHEN** a user requests a client only if the repository lacks the capability
- **THEN** the agent checks the packaged target and evidence for the requested backend before starting implementation

#### Scenario: Verify migrated development inputs

- **WHEN** a source migration moves files used by a development workflow
- **THEN** the agent resolves paths from the consumer's working directory and reports any execution limits

#### Scenario: Validate a message-only delivery change

- **WHEN** a commit message changes after the previous checks passed
- **THEN** the agent invokes the ordinary required checks on the prepared candidate and lets Bazel decide cache reuse from declared inputs
