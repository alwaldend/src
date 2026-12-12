## Purpose

Enable the publisher's repair adapter for the AtomicChat Qwen4 rental.

## ADDED Requirements

### Requirement: Apply the matching repair adapter

The Vast rollout SHALL verify the adapter checksum before enabling it and confirm the configured path and scale after startup.

#### Scenario: AtomicChat v6 is active

- **WHEN** the playbook configures the AtomicChat rental twice
- **THEN** the repair adapter is active once at scale 1 with vision and the requested context preserved
- **AND** the second run leaves the service running without a restart

#### Scenario: Another repository is active

- **WHEN** the rental serves a different repository
- **THEN** the role does not install or activate the AtomicChat adapter

#### Scenario: Startup verification fails after an argument change

- **WHEN** the restarted service fails the adapter check
- **THEN** the role restores the previous arguments and reports the failure
