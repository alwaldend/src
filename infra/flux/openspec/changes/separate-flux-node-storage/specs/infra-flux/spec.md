## ADDED Requirements

### Requirement: Separate Flux node disks

Each Flux VM SHALL have separate virtual disks for the boot system,
Talos data, and Kubernetes node data.

#### Scenario: Provision Flux nodes with fresh disks

- **WHEN** Terraform provisions the Flux control plane and worker
- **THEN** Talos keeps its installation and `STATE` volume on the boot disk
- **AND** both nodes mount `EPHEMERAL` on their Talos data disks
- **AND** both nodes mount `KUBELET` on their Kubernetes node data disks
- **AND** the control plane mounts `ETCD` on its Kubernetes node data disk
