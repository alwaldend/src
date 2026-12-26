## ADDED Requirements

### Requirement: Default Flux authentication

The Talos module SHALL authenticate the cluster-specific Flux deployment
account on control planes by default and accept an explicit opt-out.

#### Scenario: Use default trust

- **WHEN** a managed cluster renders its configuration
- **THEN** the API verifies the Flux issuer, CA, cluster audience and exact deployment account subject
- **AND** the identity uses a separate username prefix without mapped groups
- **AND** a configured API allowlist includes the Flux source address

#### Scenario: Skip trust

- **WHEN** the caller sets `flux_disabled = true`
- **THEN** setup requires no Flux issuer lookup and adds no Flux authenticator or source address
- **AND** the caller's Vault login and administrator bindings remain available
