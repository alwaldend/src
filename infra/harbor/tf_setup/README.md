---
title: Harbor cluster setup
description: Bootstrap a single Talos node on XCP-ng for Harbor
---

This root uses the [Talos cluster module](../../../projects/tf_modules/talos_cluster_xcpng/README.md)
to create `controlplane1.harbor.alwaldend.com` and bootstrap Kubernetes at
`https://api.harbor.alwaldend.com:6443`. The control plane runs workloads
with 2 vCPUs and a 2–4 GiB dynamic memory range. Review available memory
before deploying the registry. Keep registry data off the disposable VM
disks and back up the single etcd member before replacing the node.

## Provisioning order

1. Complete [Flux discovery](../../flux/tf_setup/README.md#service-account-discovery)
   and the [FluxInstance release](../../flux/tf/README.md#remote-deployment-identities).
   Reconcile the [AppRole](../approle/README.md) for read access to the
   public issuer record and verify [DC1 DNS](../dns/README.md).
   Check that the API alias resolves to the node address from dev1 and Flux.
2. Verify the [Xen Orchestra resource set](../../xcp_ng/tf/README.md)
   for `src_infra_harbor`. The synchronized Harbor identity needs the
   Talos NoCloud template, DC1 network and local storage. A new identity
   needs an initial OIDC login before the shared root can bind it.
3. From dev1, review the setup plan for one VM and the cluster resources.
   The setup backend is separate from DNS. The module writes the Talos
   client credentials and Kubernetes CA to the Harbor AppRole's `talos`
   record in Vault.

   ```sh
   bazel run //infra/harbor/tf_setup:tf_setup.plan
   bazel run //infra/harbor/tf_setup:tf_setup.apply
   ```

4. Verify that the node is Ready, schedules pods and resolves DNS.
   Check that the API accepts Harbor's Vault OIDC issuer and that
   `vault:src_infra_harbor_admins` has the `cluster-admin` binding.

## Flux access

The module's default Flux trust adds the Flux node to the API firewall
alongside the Harbor node, its pod network and dev1. The API accepts
tokens issued by `https://flux.alwaldend.com:6443` for audience `harbor`
with subject `system:serviceaccount:harbor:harbor-deployer`. It maps this
identity to the Kubernetes user `flux-admin:system:serviceaccount:harbor:harbor-deployer`
without importing groups.

Harbor opts in to [`flux_admin`](../../../projects/tf_modules/talos_cluster_xcpng/README.md#flux-authentication).
Talos creates the `flux-deployer` ClusterRoleBinding for that user alone.
It grants `cluster-admin` on Harbor. Vault administrators keep their own
binding. The deployer has no workload permissions on the Flux cluster.

After rollout, verify the binding's subject and role, then check that the
deployer authenticates as that user and can administer the cluster. Tokens
for another audience or service account must fail authentication. The
[central Flux deployment](../README.md#planned-registry-deployment) still
needs the Harbor namespace and a remote HelmRelease.
This root installs no charts.
