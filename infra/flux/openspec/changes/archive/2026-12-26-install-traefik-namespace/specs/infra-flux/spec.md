## ADDED Requirements

### Requirement: Traefik namespace ownership

The workload root SHALL manage the Traefik namespace through the shared
privileged namespace chart before installing the host port chart.

#### Scenario: Install Traefik on a fresh cluster

- **WHEN** Terraform installs the two releases
- **THEN** the namespace release stores its history in an existing system namespace
- **AND** Traefik uses the prepared namespace with namespace creation disabled
- **AND** Talos bootstrap leaves the namespace to Helm
