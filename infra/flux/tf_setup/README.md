---
title: Flux cluster provisioning
description: Provision the single Talos node for Flux on XCP-ng
---

This root uses the [Talos module](../../../projects/tf_modules/talos_cluster_xcpng/README.md)
to provision `controlplane1.flux.alwaldend.com` from the Talos NoCloud
template. The single control plane is schedulable.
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
   resolves to the control-plane address.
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
   first control plane of each [deployment target](../sync/deployers/kustomization.yaml).

## Vault token review

The [AppRole root](../approle/operator_issuer.tf) owns the Kubernetes auth
mount in Vault, the role and the signing policy. [Cluster setup](patches.tf)
configures that mount with the API endpoint and public CA from Talos.
Vault presents the [issuer's token](../kustomization/cert-manager/issuer/issuer.yaml)
to Kubernetes for review. It needs no stored reviewer credential.

On a new cluster, apply setup before Git sync. Reconcile setup after any
change to the API address or CA. The original workload root relinquished
the configuration when it was removed. The Vault provider leaves the
settings in place, so the first setup apply can show a configuration
addition for an already configured mount.

## Service account discovery

Setup publishes the API endpoint, node address and public Kubernetes CA in
a [dedicated Vault record](../../../projects/tf_modules/talos_cluster_xcpng/flux.json).
While [targets](../sync/deployers/kustomization.yaml) are registered, Talos permits
anonymous authentication for the discovery endpoints. [Flux bootstrap](../tf/README.md)
binds `system:anonymous` to the built-in `system:service-account-issuer-discovery`
role. This grants read access to the issuer document and public signing
keys. [Platform sync](../README.md#deployment-accounts) creates the deployers.

When adding a target, include its `//infra/<cluster>/dns:dnsconfig` in
[the setup inputs](BUILD.bazel) and check the API allowlist in
[the setup test](tests/cluster.tftest.hcl). Apply setup to update the
firewall. Git sync alone changes only the deployment identities.

After bootstrap, check these endpoints without credentials from the target
network over TLS using the Flux Kubernetes CA.

- `https://flux.alwaldend.com:6443/.well-known/openid-configuration` must
  report the issuer `https://flux.alwaldend.com:6443`.
- Its `jwks_uri` must serve the public signing keys at `/openid/v1/jwks`.
- An anonymous request to `/api/v1/namespaces` must still fail.

Keep the API private. Signing keys refresh through discovery. Reapply the
receiving cluster setup after changing the Flux CA, address or issuer.
