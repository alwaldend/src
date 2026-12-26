# account-import Specification

## Purpose

Allow existing Vast.ai resources to be imported through the component's
established authentication and secure Terraform backend.

## Requirements

### Requirement: Authenticated resource import

The infrastructure root SHALL expose a Terraform import command using the same
credentials, providers, configuration inputs, and backend as its plan command.
Imports SHALL remain limited to resource types supported by the provider.

#### Scenario: Import an existing supported resource

- **WHEN** an operator imports a supported resource with its declaration and identifier
- **THEN** Terraform records it in the infrastructure root's existing Vault-backed state
- **AND** the command does not require an API credential in its arguments

### Requirement: Personal-account HTTPS setting

The infrastructure root SHALL manage the personal-account ENABLE_HTTPS
environment variable with the string value `true`.

#### Scenario: Adopt the existing HTTPS setting

- **WHEN** the existing variable is imported and its reviewed value update is applied
- **THEN** its identity is preserved and a subsequent plan reports no changes

### Requirement: Preserve existing team identities

The account root SHALL read team names from a single configuration catalog
and protect declared teams against destruction. Imported account IDs SHALL
remain in state without duplication in configuration. Imports SHALL NOT
generate team keys or revoke operator-owned account keys. Temporary import
blocks SHALL be removed after successful adoption.

#### Scenario: Adopt an existing team

- **WHEN** an operator imports a supported team declared in the catalog
- **THEN** the team retains its existing account ID without replacement
- **AND** operator credentials remain outside Terraform ownership
