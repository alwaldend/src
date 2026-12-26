# terraform-backend Specification

## Purpose

The Terraform HTTP backend releases its own state lock after draining requests
and before relinquishing Vault credentials.

## Requirements

### Requirement: Release an invocation-owned state lock on shutdown

The Terraform HTTP backend SHALL release its outstanding state lock after successfully draining requests during plugin shutdown and before releasing its Vault credentials. It SHALL preserve locks it cannot establish ownership of and SHALL use a version-checked write to prevent clearing a replacement lock.

#### Scenario: Terraform exits without unlocking

- **GIVEN** Terraform acquired a state lock through the backend
- **WHEN** the plugin shuts down successfully after Terraform exits without unlocking
- **THEN** a subsequent invocation can acquire the same state lock

#### Scenario: Another invocation holds the lock

- **GIVEN** the current state lock belongs to another invocation or has no recorded owner
- **WHEN** the backend shuts down
- **THEN** the current state lock remains in Vault
