## 1. Provisioning

- [x] 1.1 Configure per-VM disks and Talos volume placement. Terraform formatting, configuration validation, and both OpenSpec checks passed.

## 2. Cluster recreation

- [x] 2.1 Replace both VMs and bootstrap empty etcd. On 2026-12-04 both nodes reached Ready. Talos reported `STATE` on `xvda`, `EPHEMERAL` on `xvdb`, and `KUBELET` on `xvdc` on both nodes, with `ETCD` also on `xvdc` on the control plane.
- [x] 2.2 Redeploy the Flux workloads. Terraform recreated five Helm releases, the FluxInstance and operator TLS certificate reached Ready, and both Terraform roots reported no changes.

## Archive review

The Talos machine configuration and virtual disks separate STATE, EPHEMERAL,
KUBELET and ETCD. The December 4 receipt verifies mounts and five Helm
releases.
