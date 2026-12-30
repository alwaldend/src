# vault-oidc-provider Specification

## Purpose

Manage a Vault OIDC client and control access to its credentials.

## Requirements

### Requirement: OIDC client read policy output

The module SHALL expose its client read policy name without exposing client credentials.

#### Scenario: Assign the read policy to a workload

- **WHEN** a consumer requests the client read policy
- **THEN** the output names the policy for the configured OIDC client
- **AND** the module exposes no client secret
