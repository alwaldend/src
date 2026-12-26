## Purpose

Allow concurrent inference on one rental while preserving each client's context budget.

## ADDED Requirements

### Requirement: Serve two independent contexts

The llama deployment SHALL serve two concurrent slots with 262144 tokens
each on the existing rental and expose the per-slot context to Codex.

#### Scenario: Concurrent requests

- **WHEN** two clients submit overlapping requests to the configured rental
- **THEN** both slots can process requests simultaneously with 262144 tokens each

#### Scenario: Server cannot supply the requested slots

- **WHEN** the server restarts with a different slot count or context
- **THEN** the role restores the previous arguments and reports failure
