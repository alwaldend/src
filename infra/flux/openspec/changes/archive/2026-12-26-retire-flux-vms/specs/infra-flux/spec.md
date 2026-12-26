## REMOVED Requirements

### Requirement: Flux VM provisioning

**Reason**: Flux no longer owns Talos guests.

**Migration**: A separate cluster owner can use the shared Talos module and the repository upgrade tools.

### Requirement: Separate Flux node disks

**Reason**: Flux no longer owns Talos guests.

**Migration**: A separate cluster owner can use the shared Talos module and the repository upgrade tools.

### Requirement: In-place Talos patch upgrades

**Reason**: Flux no longer owns Talos guests.

**Migration**: A separate cluster owner can use the shared Talos module and the repository upgrade tools.

## MODIFIED Requirements

### Requirement: Terraform workload lifecycle

Terraform SHALL manage the Flux Operator and FluxInstance as ordered releases
on an existing cluster using a dedicated state backend.

#### Scenario: Deploy to a bootstrapped cluster

- **WHEN** a cluster owner supplies the API endpoint, CA and administrator binding
- **THEN** the workload root uses the Kubernetes CA and a Vault OIDC token
- **AND** Terraform installs the mirrored operator and its CRDs before submitting the FluxInstance
- **AND** the instance selects the mirrored Flux controller images
