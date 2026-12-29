# workspace-vault-commands Specification

## Purpose

Let workspace Vault commands reuse their local AL helpers across checkouts.

## Requirements

### Requirement: Reuse workspace command helpers

The workspace Vault command map SHALL preserve the pinned CLI, arguments,
authentication selection and CA while supporting cached AL and plugins.

#### Scenario: Run the status wrapper with a warm cache

- **WHEN** a developer builds the workspace Vault status command with its helpers cached
- **THEN** the wrapper uses checkout configuration and avoids compiling the local helpers
