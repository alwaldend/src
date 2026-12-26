---
title: Flux cluster provisioning
description: Provision the single Talos node for Flux on XCP-ng
---

This root uses the [Talos module](../../../projects/tf_modules/talos_cluster_xcpng/README.md)
to provision `controlplane1.flux.alwaldend.com` from the Talos NoCloud
template. The control plane also runs Flux, Traefik and cert-manager.
The module configures gateway DNS, the Forgejo registry CA, the API
allowlist and Vault authentication. This root supplies the client subnets
and administrator binding. It sets `flux_disabled = true` so bootstrap
never depends on its own issuer record.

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
   VictoriaMetrics, the public gateway's private WireGuard address and the
   first control plane of each [deployment target](../deployment-targets.json).
4. Install the [workloads](../tf/README.md#metallb-and-traefik).
   Verify the MetalLB announcement and backend TLS on TCP 443 before
   updating [public ingress](../../ingress/README.md).

## Service account discovery

Setup publishes the API endpoint, node address and public Kubernetes CA in
a [dedicated Vault record](../../../projects/tf_modules/talos_cluster_xcpng/flux.json).
The [FluxInstance chart](../tf/README.md#remote-deployment-identities) grants
the anonymous user the built-in `system:service-account-issuer-discovery`
role while there are registered targets. Every client allowed through the
private API firewall can read the discovery document and public keys.

Plan for a brief API interruption on each single-node cluster. Talos
[tracks authentication changes in the static pod configuration](https://github.com/siderolabs/talos/blob/v1.14.8/internal/app/machined/pkg/controllers/k8s/render_config_static_pods.go#L223-L231).
Wait for the Flux API to become ready before updating the FluxInstance.

Before configuring a target, check these endpoints over TLS with the Flux
Kubernetes CA from the target network.

- `https://flux.alwaldend.com:6443/.well-known/openid-configuration` must
  report the issuer `https://flux.alwaldend.com:6443`.
- Its `jwks_uri` must serve the public signing keys at `/openid/v1/jwks`.
- An anonymous request to `/api/v1/namespaces` must still fail.

Keep the API private. Signing keys refresh through discovery. Reapply the
receiving cluster setup after changing the Flux CA, address or issuer.
