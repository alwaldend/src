---
title: Flux XCP-ng nodes
---

This root provisions two Talos NoCloud VMs on XCP-ng through Xen Orchestra.
`controlplane1.flux.alwaldend.com` runs the API server and etcd.
`worker1.flux.alwaldend.com` joins as a schedulable worker. Both nodes use
`https://flux.alwaldend.com:6443` as the cluster endpoint. Deploy the private
node records through [Flux DNS](../dns/README.md) before provisioning.
The worker's container runtime uses the Vault server CA to verify the
Forgejo image registry.
The VM template lookup and the Flux resource set specify the same Talos
template label directly.

The `src_infra_flux` Vault AppRole signs in to Xen Orchestra through Vault
OIDC. AL injects the invocation-scoped XO token and revokes it on normal
shutdown. Flux can provision within its assigned resource set. The state
backend uses the same AppRole and the dedicated `tf_backend/xcp_ng_setup`
path.

The Talos Terraform provider manages the cluster secrets and generates the
role-specific machine configurations and the administrator's `talosconfig`.
Terraform renders the site's Talos settings from YAML templates. Xen
Orchestra supplies the resulting machine configuration on the NoCloud drive
at first boot, so the Talos management API starts with mutual TLS. The protected
Terraform state contains the cluster secrets and the NoCloud user-data.
Terraform publishes the client configuration, Kubernetes API endpoint, and
Kubernetes CA in the Flux AppRole's Vault KV.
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
machine configuration on first boot. Edits to the resolver take effect on
the next explicitly provisioned replacement VM. The running guest keeps its
current DNS settings.

The Talos ingress rule restricts the Kubernetes API on TCP port `6443`.
It permits node-local and pod traffic, the worker, the dev1 deployment host, Vault for
TokenReview, and VictoriaMetrics for monitoring. The external clients are
allowed by individual host address. Kubernetes permits anonymous health
requests to `/livez` and `/readyz` for the kubelet probes. Access to
Kubernetes resources uses the configured credentials and authorization rules.
At Kubernetes bootstrap, Talos installs the cluster role binding for the
Flux deployment AppRole's Vault group.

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

To rebuild only the control plane with the existing cluster identity, request
`-replace='xenorchestra_vm.flux["controlplane1"]'`. This destroys its etcd
disk and all Kubernetes state on it. To rebuild both nodes with the existing
cluster identity, pass the same flag for `worker1` in the same apply. Reconcile
the [workload root](../tf/README.md) once both nodes are Ready.

To rotate the cluster identity as well,
recreate both VMs and the cluster secrets together so the worker boots with
the new credentials. Terraform publishes the client configuration to Vault.

```sh
bazel run //infra/flux/tf_setup:tf_setup.apply -- \
  -replace=talos_machine_secrets.flux \
  '-replace=xenorchestra_vm.flux["controlplane1"]' \
  '-replace=xenorchestra_vm.flux["worker1"]'
```

Check the node's Talos version over mutual TLS. The Vault reader streams
the client configuration to the pinned client, including the endpoint and
node name. This checks the management API. Before deploying workloads,
check Kubernetes readiness at `/readyz` on the private API endpoint.

```sh
bazel run //infra/flux:talos_config_get | \
  bazel run //tools/talosctl -- --talosconfig /dev/stdin version
```
