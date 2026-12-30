## ADDED Requirements

### Requirement: Flux namespace ownership

The bootstrap root SHALL manage `flux-system` throughout its lifetime and keep the Namespace out of the FluxInstance inventory.

#### Scenario: Install or reconcile Flux

- **WHEN** the bootstrap and FluxInstance are rendered
- **THEN** bootstrap supplies the namespace with restricted Pod Security warnings and pruning disabled
- **AND** the FluxInstance omits the Namespace while retaining its controllers and Git sync

#### Scenario: Transfer an existing installation

- **WHEN** Flux Operator reconciles an inventory that previously included the namespace
- **THEN** the namespace retains its UID and the bootstrap provider's last-applied annotation survives subsequent reconciliations
