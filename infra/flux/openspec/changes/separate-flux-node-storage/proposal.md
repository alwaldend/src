## Why

The Flux Talos nodes currently place the operating system and Kubernetes node
data on the same virtual disk. Separate the boot, Talos data, and Kubernetes
node data allocations so each has its own capacity.

## What Changes

- Provision three virtual disks for each Flux VM.
- Place the Talos `EPHEMERAL` volume on the Talos data disk and the
  `KUBELET` volume and control-plane `ETCD` volume on the node data disk.
- **BREAKING** Replace both Flux VMs, bootstrap an empty etcd, and redeploy
  Terraform-managed workloads.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `infra-flux` gains requirements for Flux VM disk layout and Talos volume placement.

## Impact

Flux VM provisioning, cluster bootstrap, and workload deployment on the
existing XCP-ng host.
