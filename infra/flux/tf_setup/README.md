---
title: Flux XCP-ng nodes
---

This root provisions two Talos NoCloud VMs on XCP-ng through Xen Orchestra.
`controlplane1.flux.alwaldend.com` runs the API server and etcd.
`worker1.flux.alwaldend.com` joins as a schedulable worker. Both nodes use
`https://flux.alwaldend.com:6443` as the cluster endpoint. Deploy the private
node records through [Flux DNS](../dns/README.md) before provisioning.
Both nodes’ container runtimes use the Vault server CA to verify the
Forgejo image registry.
The VM template lookup and the Flux resource set specify the same Talos
template label directly.

The `src_infra_flux` Vault AppRole signs in to Xen Orchestra through Vault
OIDC. AL injects the invocation-scoped XO token and revokes it on normal
shutdown. Flux can provision within its assigned resource set. The state
backend uses the same AppRole and the dedicated `tf_backend/xcp_ng_setup`
path.

The Talos Terraform provider manages the cluster secrets and generates the
role-specific machine configurations.
Terraform renders the site's Talos settings from YAML templates. Xen
Orchestra supplies the resulting machine configuration on the NoCloud drive
at first boot, so the Talos management API starts with mutual TLS. The protected
Terraform state contains the cluster secrets and the NoCloud user-data.
The [cluster declaration](../BUILD.bazel) owns the cluster name and API
endpoints. Terraform publishes the Talos CA, client certificate, client key
and Kubernetes CA to the Flux AppRole's Vault KV.
Terraform then uses the Talos management API to bootstrap etcd.

Each node has three virtual disks in the XCP-ng `Local storage` repository.

| Disk                 | Capacity | Talos volumes                                           |
| -------------------- | -------- | ------------------------------------------------------- |
| Boot                 | 20 GiB   | Talos installation and `STATE`                          |
| Talos data           | 24 GiB   | `EPHEMERAL` (`/var`)                                    |
| Kubernetes node data | 32 GiB   | `KUBELET` on both nodes and `ETCD` on the control plane |

Talos provisions these volumes on first boot. Replacing a VM replaces its
disks. Replacing the control plane discards its etcd data, so the setup root
bootstraps a new cluster. The cluster secrets are reused unless they are
explicitly replaced.

The node uses the DC1 resolver at `192.168.10.1` for private DNS, including
the Vault OIDC issuer. Talos reads `ResolverConfig` from the generated
machine configuration on first boot. Worker resolver edits take effect on
the next explicitly provisioned replacement VM. The running worker keeps its
current DNS settings.

The Talos ingress rule restricts the Kubernetes API on TCP port `6443`.
It permits node-local and pod traffic, the worker, the dev1 deployment host, Vault for
TokenReview, VictoriaMetrics for monitoring, and both shared Traefik gateways.
The DC1 gateway uses its LAN record and the public gateway uses its WireGuard
address from the ingress inventory. The external clients are
allowed by individual host address. Kubernetes permits anonymous health
requests to `/livez` and `/readyz` for the kubelet probes. Access to
Kubernetes resources uses the configured credentials and authorization rules.
At Kubernetes bootstrap, Talos installs the cluster role binding for the
Flux deployment AppRole's Vault group.

NoCloud data is a first-boot input. Terraform also submits the full generated
control-plane configuration through the Talos API in `no_reboot` mode. Review
any differences from the running configuration before applying. Stop if a VM
replacement or reboot is required. Verify `https://flux.alwaldend.com:6443/readyz`
from both gateways using the cluster CA.

Before the first provisioning run, synchronize the AppRole's XO identity if
needed, then reconcile the `src_infra_flux` resource set using the
[Xen Orchestra workflow](../../xcp_ng/tf/README.md).

```sh
XO_BOOTSTRAP_APPROLE=src_infra_flux bazel run //infra/xcp_ng/cmd/xo_login:bootstrap
bazel run //infra/xcp_ng/tf:tf.plan -- '-target=xenorchestra_resource_set.approles["src_infra_flux"]'
bazel run //infra/xcp_ng/tf:tf.apply -- '-target=xenorchestra_resource_set.approles["src_infra_flux"]'
```

Run the provisioning targets from the repository root. Review the plan
displayed by the interactive apply before confirming.

```sh
bazel run //infra/flux/tf_setup:tf_setup.plan
bazel run //infra/flux/tf_setup:tf_setup.apply
```

## Upgrade Talos in place

The [shared Talos upgrade target](../../../tools/talos/README.md#roll-out-patch-releases)
uses the same [cluster declaration](../BUILD.bazel) as Terraform. Bazel
generates the machine-type map for provisioning. The installer target
supplies the registry inventory and required extensions.

Terraform uses the DNS inventory for static networking. During upgrades,
Talos reports member addresses through the authenticated control plane.
The command verifies member IDs and roles against the cluster declaration
before changing any node and after each reboot.

For the first migration from a stored `talosconfig`, review the setup
plan and apply the credential update through this root before running
the new launcher. The KV entry should change in place. Stop if the plan
replaces a VM or regenerates cluster secrets. Use the updated workload
root with this KV format. Older KV versions retain the previous payload
according to Vault retention settings.

Run the following check from the deployment host. AL injects the three
Talos credential fields for Flux. The command builds the client context
in memory and streams it to the pinned client. Missing fields stop the
check. It checks cluster health, node versions and the Xen guest agent
without pulling an installer or changing either VM.

```sh
bazel run //infra/flux:talos_upgrade
```

The pinned talosctl release selects the target version. Both nodes must
already be on that major and minor release. A newer node blocks the
whole upgrade. Before applying, take and verify an etcd snapshot in
protected storage and schedule downtime. The single control plane takes
the API offline during its reboot. Workloads on the single worker can be
unavailable while it drains and reboots.

[Build and publish the NoCloud installer](../../images/defs/talos_nocloud/README.md#publish-an-installer)
before upgrading. The workflow reads the Forgejo reference from the Images
inventory and requires its version to match talosctl. Both check and apply
verify the remote digest when a patch is pending. Apply sets the site CA
for Forgejo on each outdated node through a no-reboot Talos configuration
patch before pulling the installer by digest.

```sh
bazel run //infra/flux:talos_upgrade -- --apply
```

Run one upgrade at a time. The command drains and upgrades the control
plane first, waits for recovery and checks the cluster before proceeding
to the worker. On failure, inspect the affected node and restore health
before retrying. Nodes already at the target version are skipped. A
failed guest-agent check requires repair before the next rollout.

Terraform uses the selected template when creating a VM and ignores
later changes to that template on existing VMs. An explicit replacement
or other replacement-triggering change still discards disks. Keep the
machine configuration version, Kubernetes version and cluster secrets
unchanged for an OS patch.

## Rebuild nodes

To rebuild only the control plane with the existing cluster identity, request
`-replace='module.flux["controlplane1"].xenorchestra_vm.this'`. This destroys its etcd
disk and all Kubernetes state on it. To rebuild both nodes with the existing
cluster identity, pass the same flag for `worker1` in the same apply. Reconcile
the [workload root](../tf/README.md) once both nodes are Ready.

To rotate the cluster identity as well,
recreate both VMs and the cluster secrets together so the worker boots with
the new credentials. Terraform updates the client credentials in Vault.

```sh
bazel run //infra/flux/tf_setup:tf_setup.apply -- \
  -replace=talos_machine_secrets.flux \
  '-replace=module.flux["controlplane1"].xenorchestra_vm.this' \
  '-replace=module.flux["worker1"].xenorchestra_vm.this'
```

Run the [read-only upgrade check](#upgrade-talos-in-place) to verify the
management API and node versions over mutual TLS. Before deploying
workloads, check Kubernetes readiness at `/readyz` on the private API endpoint.
