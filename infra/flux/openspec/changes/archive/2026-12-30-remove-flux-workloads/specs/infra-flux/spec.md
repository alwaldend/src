## MODIFIED Requirements

### Requirement: Remote deployment identities

Cluster setup SHALL publish the public issuer metadata independently of the Flux deployment. Client subnets and issuer discovery authentication SHALL remain configured on the API. Setup SHALL NOT install workload identities or authorize anonymous discovery through RBAC.

#### Scenario: Register Harbor

- **WHEN** Harbor remains registered without a Flux installation
- **THEN** the issuer record contains only the endpoint, source address and public Kubernetes CA
- **AND** the Flux cluster skips trust in itself
- **AND** no workload release provisions the Harbor deployer or grants discovery access

## REMOVED Requirements

### Requirement: Terraform workload lifecycle

**Reason**: The workload root and both project charts are retired.
**Migration**: Keep Talos provisioning in the independent setup root.

### Requirement: MetalLB ingress and certificate controllers

**Reason**: The cluster has no managed application ingress.
**Migration**: Retain the reserved DNS address without advertising it.

### Requirement: Operator web access

**Reason**: The Operator is uninstalled.
**Migration**: Keep the URL reserved and document the unavailable backend.

### Requirement: External gateway discovery

**Reason**: The cluster no longer runs a discovery release.
**Migration**: The reusable chart stays with ingress.

### Requirement: Operator ingress identities

**Reason**: The issuer and web access bindings were part of the removed deployment.
**Migration**: Preserve the independently managed Vault AppRole root.

### Requirement: Bootstrap platform Git sync

**Reason**: The cluster no longer runs Flux controllers.
**Migration**: Reserve the platform sync path for a future bootstrap.

### Requirement: Local Kustomize inputs

**Reason**: The controller patch was owned by the removed FluxInstance.
**Migration**: Keep the repository vendoring policy for the next installation.
