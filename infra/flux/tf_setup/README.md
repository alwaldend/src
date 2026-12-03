---
title: Flux XCP-ng VM
---

This root provisions the Talos NoCloud control-plane VM on XCP-ng through
Xen Orchestra. It reads the host address from [Flux DNS](../dns/dnsconfig.json).
The VM template lookup and the Flux resource set specify the same Talos
template label directly.

The `src_infra_flux` Vault AppRole signs in to Xen Orchestra through Vault
OIDC. AL injects the invocation-scoped XO token and revokes it on normal
shutdown. Flux can provision within its assigned resource set. The state
backend uses the same AppRole and the dedicated `tf_backend/xcp_ng_setup`
path.

The Talos Terraform provider manages the cluster secrets and generates the
control-plane machine configuration and the administrator's `talosconfig`.
Terraform renders the site's Talos settings from YAML templates. Xen
Orchestra supplies the resulting machine configuration on the NoCloud drive
at first boot, so the Talos management API starts with mutual TLS. The protected
Terraform state contains the cluster secrets and the NoCloud user-data.
Terraform publishes the client configuration, Kubernetes API endpoint, and
Kubernetes CA in the Flux AppRole's Vault KV.
Terraform then uses the Talos management API to bootstrap etcd. Replacing
the single control-plane VM replaces its etcd disk, so the setup root
bootstraps a new cluster on the replacement. The cluster secrets are reused
unless they are explicitly replaced.

The node uses the DC1 resolver at `192.168.10.1` for private DNS, including
the Vault OIDC issuer. Talos reads `ResolverConfig` from the generated
machine configuration on first boot. Edits to the resolver take effect on
the next explicitly provisioned replacement VM. The running guest keeps its
current DNS settings.

The Talos ingress rule restricts the Kubernetes API on TCP port `6443`.
It permits node-local and pod traffic, the dev1 deployment host, Vault for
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

For a fresh cluster identity on a new VM, request both replacements in
the same apply. This destroys the current VM and boot disk and issues
new cluster credentials. Terraform publishes the new client configuration
to the existing Vault path.

```sh
bazel run //infra/flux/tf_setup:tf_setup.apply -- \
  -replace=talos_machine_secrets.flux -replace=xenorchestra_vm.flux
```

Check the node's Talos version over mutual TLS. The Vault reader streams
the client configuration to the pinned client, including the endpoint and
node name. This checks the management API. Before deploying workloads,
check Kubernetes readiness at `/readyz` on the private API endpoint.

```sh
bazel run //infra/flux:talos_config_get | \
  bazel run //tools/talosctl -- --talosconfig /dev/stdin version
```
