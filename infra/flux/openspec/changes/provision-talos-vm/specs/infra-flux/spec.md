## MODIFIED Requirements

### Requirement: Flux VM provisioning

Flux SHALL use an invocation-scoped Xen Orchestra session issued for the
Flux Vault AppRole to clone the pinned Talos NoCloud template. The VM
provisioning root SHALL manage the cluster secrets, generate the Talos
machine configurations and client credentials, and publish the client credentials
in the Flux AppRole's Vault KV.

#### Scenario: Provision the guest

- **WHEN** the Flux VM provisioning root is applied
- **THEN** the VM uses the existing Flux host address and the Talos template
- **AND** the VM receives its generated machine configuration at first boot
- **AND** the client assembled from Vault credentials and repository endpoints authenticates to the Talos management API
- **AND** the setup root bootstraps etcd on the control-plane node with the generated Talos client credentials

#### Scenario: Resolve the private Vault issuer

- **WHEN** a new or replacement control plane starts for the first time
- **THEN** Talos uses the DC1 resolver for DNS, including discovery of the Vault OIDC issuer

#### Scenario: Join a worker

- **WHEN** Terraform provisions the Flux nodes
- **THEN** `worker1` joins `controlplane1` through the stable Kubernetes endpoint with a worker machine configuration generated from the existing cluster secrets
- **AND** the worker can schedule ordinary workloads while the control plane retains its scheduling taint
- **AND** the control-plane firewall admits the worker's individual address on TCP 6443
- **AND** the worker verifies the Forgejo registry with the Vault server CA when pulling container images

#### Scenario: Replace the provisioned guest

- **WHEN** Terraform replaces the VM while retaining the managed cluster secrets
- **THEN** the new VM boots with the same cluster identity
- **AND** Terraform bootstraps etcd on its new boot disk
- **AND** a subsequent plan reports no changes

#### Scenario: Explicitly replace the cluster identity and VM

- **WHEN** an operator requests replacement of both Terraform resources
- **THEN** the replacement VM boots with fresh cluster credentials
- **AND** the updated Vault credentials authenticate with the new Talos CA

#### Scenario: Restrict the Kubernetes API port

- **WHEN** a client connects to TCP port `6443`
- **THEN** the ingress rule permits node-local and pod traffic and the individual worker, dev1, Vault, and VictoriaMetrics hosts
- **AND** the node drops connections from other sources arriving on its VM network interface
- **AND** the kubelet can use the anonymous `/livez` and `/readyz` probes

### Requirement: Terraform workload lifecycle

Terraform SHALL manage the Flux Operator and FluxInstance as ordered releases
using a dedicated state backend.

#### Scenario: Deploy to a bootstrapped cluster

- **WHEN** an operator applies the workload root
- **THEN** Terraform installs the mirrored operator and its CRDs before submitting the FluxInstance
- **AND** the launcher connects to the private Kubernetes API with the generated cluster CA and a Vault OIDC token
- **AND** Talos supplies the Flux Vault administrators' cluster role binding at Kubernetes bootstrap
- **AND** the instance selects the mirrored Flux controller images

## REMOVED Requirements

### Requirement: Minimal K3s bootstrap

**Reason**: The Flux VM boots Talos and receives its machine configuration on the NoCloud drive.
**Migration**: Deliver the existing Kubernetes administrator binding through the Talos inline manifest at cluster bootstrap.
