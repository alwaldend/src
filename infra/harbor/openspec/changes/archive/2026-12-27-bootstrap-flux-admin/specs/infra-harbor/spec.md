## MODIFIED Requirements

### Requirement: Authenticate the Flux deployer

Harbor SHALL opt into the shared Talos module's Flux administrator binding
alongside Vault administrator authentication.

#### Scenario: Prepare Harbor for reconciliation

- **WHEN** Harbor setup reads the Flux issuer
- **THEN** the Harbor AppRole has read access only to the separate public issuer record in Flux's Vault subtree
- **AND** the Harbor audience and Harbor deployment account are required
- **AND** only the mapped Harbor deployer receives the Flux cluster-admin grant on Harbor
- **AND** Harbor setup installs no registry release
