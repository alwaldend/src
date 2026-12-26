## ADDED Requirements

### Requirement: Authenticate the Flux deployer

Harbor SHALL use the shared Talos module's default Flux trust alongside Vault
administrator authentication.

#### Scenario: Prepare Harbor for reconciliation

- **WHEN** Harbor setup reads the Flux issuer
- **THEN** the Harbor AppRole has read access only to the separate public issuer record in Flux's Vault subtree
- **AND** the Harbor audience and Harbor deployment account are required
- **AND** this trust grants no workload or administrator role to Flux
