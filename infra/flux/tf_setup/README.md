---
title: Flux cluster provisioning
description: Provision the single Talos node for Flux on XCP-ng
---

This root uses the [Talos module](../../../projects/tf_modules/talos_cluster_xcpng/README.md)
to provision `controlplane1.flux.alwaldend.com` from the Talos NoCloud
template. The control plane also runs Flux, Traefik and cert-manager.
The module configures gateway DNS and the Forgejo registry CA. This root
supplies the API firewall, Vault authentication and administrator bindings.

The VM has 2 vCPUs and a 2–4 GiB dynamic memory range. The floor matches
the [Talos control-plane minimum](https://docs.siderolabs.com/talos/v1.14/getting-started/system-requirements).
[XCP-ng can reclaim memory down to the floor during migration](https://docs.xcp-ng.org/vms/).
Verify guest balloon support and available memory under load before
migrating. Memory pressure can interrupt the API and reconciliation.
The node holds the only etcd member. Back it up before replacing the VM.

## Provisioning order

1. Reconcile the [AppRole](../approle/README.md) root. For a fresh cluster,
   reconcile [DNS](../dns/README.md) before setup. Verify the API name
   resolves to the control-plane address. When upgrading with working
   API DNS, defer DNS changes until the
   [Operator cutover](../tf/README.md#cut-over-the-operator-url).
2. From dev1, check the `src_infra_flux` Xen Orchestra resource set has the
   template, local storage and DC1 network. Review the setup plan and
   confirm only the single expected VM and its cluster resources.

   ```sh
   bazel run //infra/flux/tf_setup:tf_setup.plan
   bazel run //infra/flux/tf_setup:tf_setup.apply
   ```

3. Verify that the node is Ready, accepts workloads and has working DNS.
   The module stores the Kubernetes CA and Talos credentials in Vault.
   The API trusts the Vault OIDC issuer and binds `vault:src_infra_flux_admins`
   to `cluster-admin`. The API firewall allows the node, pods, dev1, Vault,
   VictoriaMetrics and the public gateway's private WireGuard address.
4. Install the [workloads](../tf/README.md#metallb-and-traefik).
   Verify the MetalLB announcement and backend TLS on TCP 443 before
   updating [public ingress](../../ingress/README.md).
