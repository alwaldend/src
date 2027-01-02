## ADDED Requirements

### Requirement: Platform-managed deployers

Platform Git sync and Flux API setup SHALL share one list of target overlays. A local Kustomize build SHALL render a dedicated namespace and a matching deployment ServiceAccount per target with automatic token mounting disabled. The deployer configuration SHALL NOT grant hub permissions or register remote workloads.

#### Scenario: Register Harbor and a second target

- **WHEN** the target names are `harbor` and `lab`
- **THEN** the hub creates `harbor/harbor-deployer` and `lab/lab-deployer` in their respective namespaces
- **AND** each namespace is protected from automatic pruning while its deployer remains eligible for removal

#### Scenario: Reject a reserved namespace

- **WHEN** a target names the Flux namespace or a reserved Kubernetes namespace
- **THEN** the offline platform check rejects the target
