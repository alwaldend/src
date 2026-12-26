## ADDED Requirements

### Requirement: Single-node Talos provisioning

Harbor SHALL use the shared Talos module to provision a single schedulable
control plane on XCP-ng under the Harbor AppRole. Setup SHALL use dedicated
state and store cluster credentials in Harbor's Vault namespace. Workload
delivery SHALL remain separate from this Terraform root.

#### Scenario: Bootstrap the Harbor node

- **WHEN** the setup root provisions the cluster
- **THEN** the node uses the Harbor control-plane A record and the API uses the Harbor API alias on TCP 6443
- **AND** setup creates no worker or application release

#### Scenario: Restrict cluster administration

- **WHEN** Kubernetes accepts administrative requests
- **THEN** the API firewall admits only the node, its pod network, dev1 and the Flux node
- **AND** the Vault administrator binding grants cluster administration to the Harbor administrators group
