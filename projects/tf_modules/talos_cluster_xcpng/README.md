---
title: Talos clusters on XCP-ng
description: Provision Talos NoCloud guests and bootstrap Kubernetes through Xen Orchestra
---

Use `//projects/tf_modules/talos_cluster_xcpng` in the calling Terraform
package's data. Supply the repository's Talos, Vault and Xen Orchestra providers,
authenticated provider sessions, and a protected state backend.
The caller owns DNS records, the Kubernetes API endpoint, the NoCloud template
with Xen guest tools, and the Xen Orchestra resource set.

## Example

From a root at `infra/<project>/tf_setup`, replace the example labels and
addresses with the project's inventory. Provide a stable endpoint that
resolves to the control plane or a load balancer before first boot.

```hcl
module "cluster" {
  source           = "../../../projects/tf_modules/talos_cluster_xcpng"
  cluster_name     = "lab"
  cluster_endpoint = "https://api.lab.example.org:6443"
  bootstrap_node   = "alpha"
  vault            = { path = "clusters/lab/talos" }

  xcpng = {
    template           = "Talos NoCloud"
    storage_repository = "lab storage"
    network            = "lab LAN"
    resource_set       = "lab"
  }
  network = {
    gateway       = "192.0.2.1"
    prefix_length = 25
  }
  kubernetes_api = {
    allowed_subnets = ["192.0.2.10/32", "192.0.2.11/32", "10.244.0.0/16", "198.51.100.10/32"]
  }
  nodes = {
    alpha = { machine_type = "controlplane", address = "192.0.2.10" }
    beta  = { machine_type = "worker", address = "192.0.2.11" }
  }
}
```

## Flux authentication

`flux_disabled` defaults to `false`. Terraform reads the Flux issuer,
public Kubernetes CA and source address from the [public issuer record](flux.json). Grant the setup identity
read access to that exact KV v2 data path. Configure Flux discovery before
applying a managed cluster. Set `flux_disabled = true` on Flux itself
and on independent clusters to skip this dependency entirely.

The cluster name supplies the JWT audience and the namespace on Flux.
For `lab`, the only accepted Flux subject is
`system:serviceaccount:lab:lab-deployer`. By default, `flux_admin = false`
authenticates this account as `flux:system:serviceaccount:lab:lab-deployer`
without granting deployment rights. Use the `flux_username` output for
separate RoleBindings when access should be limited to specific namespaces.

Set `flux_admin = true` only for trusted deployments on a dedicated cluster.
Talos creates a `flux-deployer` ClusterRoleBinding that grants `cluster-admin`
to the mapped user `flux-admin:system:serviceaccount:lab:lab-deployer`.
This includes all namespaces, Secrets and RBAC. Anyone who controls a chart
deployed with this identity can administer the destination cluster.
The module rejects `flux_admin = true` together with `flux_disabled = true`.

When disabling admin access, apply the change to every control plane and
verify the mapped username and permissions using a fresh request. Once the
API servers reload, the ordinary `flux:` user no longer matches the admin
binding. Talos can retain the binding until [manifest synchronization](https://docs.siderolabs.com/kubernetes-guides/advanced-guides/upgrading-kubernetes#kubernetes-manifest-synchronization).
Review any independent grants or credentials the administrator created.

Set `kubernetes_api.vault_oidc` with
`issuer` and `audience` to retain Vault login alongside Flux.
Only the issuer cluster needs `kubernetes_api.issuer_discovery` and a
corresponding discovery role binding.

## Single-node cluster

To run workloads on one VM, use these settings in the module call above.
Point the API endpoint at this VM and adjust the example firewall to the
single node and your deployment host.

```hcl
single_node    = true
bootstrap_node = "alpha"
nodes = {
  alpha = { machine_type = "controlplane", address = "192.0.2.10" }
}
```

`single_node` defaults to `false`. Enabling it requires exactly one node,
the bootstrap control plane. The module removes the
[Talos 1.14 scheduling taint](https://docs.siderolabs.com/talos/v1.14/deploy-and-manage-workloads/workloads-on-controlplane)
before applying caller patches. The control-plane and external load
balancer exclusion labels stay in place.

The Kubernetes API and all workloads share the same downtime during a
reboot. Back up the sole etcd member and keep persistent application data
outside the disposable VM disks. Disable `single_node` when adding workers.

## Machine configuration

The module sets the hostname, disk layout and static NoCloud network.
Each node's key is its hostname unless you set `hostname`. Use distinct
cluster names on a shared LAN. The cluster name and hostname determine
each VM's MAC address, so keep both stable.

Every node uses `network.gateway` for DNS by default. Set
`network.nameservers` to an ordered list of addresses to replace the
gateway, or to `[]` to supply your own `ResolverConfig` patch.

Talos trusts the repository's server CA for image pulls from
`forgejo.alwaldend.com` only. Set `trust_forgejo_registry = false` to
omit this `RegistryTLSConfig` patch.

Talos applies the caller's [configuration patches](https://docs.siderolabs.com/talos/v1.14/configure-your-talos-cluster/system-configuration/patching)
after the module defaults in this order.

1. `patches.common` applies to every node.
2. `patches.controlplane` or `patches.worker` applies to the matching role.
3. `nodes.<key>.patches` applies to that node alone.

Each list is optional. Pass patch contents in the desired order. A file can
contain several YAML documents. Use separate list entries to patch the same
document twice. For example, add `patches = [file("${path.module}/config/beta.yaml")]`
inside `beta` to override a worker setting on that node.

Use `kubernetes_api.allowed_subnets` to manage the API firewall. The module
adds the Flux node to a nonempty allowlist unless Flux trust is disabled.
Ensure every node can resolve the endpoint during bootstrap. The example allows TCP 6443 from the two
nodes, the pod subnet and a deployment host. Update the rule when adding
nodes or clients. The module supplies no Kubernetes API allowlist if you
omit it. If you supply a custom [firewall patch](examples/firewall.yaml),
include any required Flux address yourself. The runner also needs Talos API
access to each node on TCP 50000.

## Node storage

The [seeded VM module](../xenorchestra_vm/README.md#lifecycle-variants)
creates four virtual disks per node in the selected storage repository.

| Disk                  | Control plane                            | Worker                        |
| --------------------- | ---------------------------------------- | ----------------------------- |
| Boot and state        | 20 GiB                                   | 20 GiB                        |
| `EPHEMERAL` at `/var` | 32 GiB, including kubelet and containerd | 32 GiB, including kubelet     |
| `LOG` at `/var/log`   | 16 GiB                                   | 16 GiB                        |
| Role-specific data    | 20 GiB for `ETCD`                        | 64 GiB for `CRI` (containerd) |

Each data volume grows to fill its own disk. Talos matches data disks by
size and excludes the system disk, including the 20 GiB control-plane boot
disk. Keep data disk sizes distinct within a node. Talos chooses the
[system volume layout](https://docs.siderolabs.com/talos/v1.14/configure-your-talos-cluster/storage-and-disk-management/disk-management/system)
at provisioning time. Rebuild existing nodes to change the backing of a volume.

Logs under `/var/log` cannot fill the guest's `/var` filesystem. Keep log
rotation enabled and monitor free space on the log mount directly because
[kubelet accounting](https://kubernetes.io/docs/concepts/storage/ephemeral-storage/)
can miss separate filesystems. Monitor physical capacity on the shared
repository too. A full repository affects all its guests.

## Lifecycle

The defaults target Talos v1.14 and Kubernetes 1.37.1. Each node gets two
vCPUs and 4 GiB of fixed RAM unless overridden with `cpus` or `memory_gib`.
To request ballooning, set the node's `memory_min_gib` below `memory_gib`.
Omitting the minimum keeps RAM fixed at the configured maximum.

Verify guest balloon support and size the minimum for all workloads.
[XCP-ng can shrink a VM to its minimum during live migration](https://docs.xcp-ng.org/vms/).
[Talos 1.14 requires at least 2 GiB for a control plane](https://docs.siderolabs.com/talos/v1.14/getting-started/system-requirements).

NoCloud seeds each VM. Terraform submits subsequent machine configuration
changes through the Talos API in `no_reboot` mode. Template changes apply
to new VMs only. VM replacement discards the associated disks. Back up
etcd before replacing control planes. Keep the bootstrap key stable and
use a separate deployment procedure for recovery and OS upgrades. Check
Kubernetes readiness and worker registration before installing workloads.

## Credentials

The module writes the base64 Talos client fields (`talos_ca`, `talos_crt`,
`talos_key`) and PEM `kubernetes_ca` to Vault KV v2. Set `vault.path` to a
dedicated cluster path relative to `vault.mount` (default `secrets`).
The Vault write uses `data_json_wo` and a content-derived revision. The
module returns `vm_ids` keyed by node, the public `kubernetes_ca` and
`flux_username` (null when Flux trust is disabled).

Protect Terraform state and Xen Orchestra access. The Talos provider stores
machine secrets in state and the NoCloud seed contains credentials.

Run `bazel test //projects/tf_modules/talos_cluster_xcpng:all` for offline
configuration generation and mocked infrastructure tests.
