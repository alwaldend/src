---
title: flux
date: 2026-06-29
description: Single-node Talos cluster, Flux workloads, DNS and Vault identities
tags:
  - flux
  - dns
  - vault
---

Flux runs on one Talos VM on XCP-ng. The control plane also runs the
workloads. A node reboot interrupts reconciliation and Operator access.
Each Terraform root has separate state.

1. [AppRole](approle/README.md) manages the Vault identities and OIDC clients.
2. [DNS](dns/README.md) publishes the node, API and Operator records.
3. [Cluster setup](tf_setup/README.md) provisions the VM, bootstraps
   Kubernetes and publishes the cluster CA in Vault.
4. [Workloads](tf/README.md) installs MetalLB, Traefik, cert-manager, the
   Flux Operator and FluxInstance.

## Architecture

Terraform provisions `controlplane1.flux.alwaldend.com` with the shared
[Talos module](../../projects/tf_modules/talos_cluster_xcpng/README.md).
Helm installs the Flux Operator and creates the `flux` FluxInstance through
the private Kubernetes API. The Operator watches that resource and reconciles
the Flux controller deployments. Each arrow starts at the component taking
the named action. Harbor trusts the Flux API as its service account
issuer. The registry deployment path is planned.

[![Flux deployment, Operator access and Harbor's trust in the Flux service account issuer](docs/assets/architecture.svg)](docs/assets/architecture.svg)

## Operator network access

[Flux Status](https://operator.flux.alwaldend.com) uses the same URL
inside and outside DC1. [Split DNS](../ingress/README.md#split-dns) sends
DC1 browsers directly to cluster Traefik over HTTPS. MetalLB announces
its address on the LAN. DC1 browsers must trust the Vault CA that signs
the certificate for `operator.flux.alwaldend.com`.

Public browsers connect to the public gateway with a client certificate.
The gateway connects to the same MetalLB address over WireGuard and
verifies the certificate against the Operator hostname.

[![Public and DC1 browser routes to the Flux Operator and Vault](docs/assets/network-access.svg)](docs/assets/network-access.svg)

Both routes use Vault login. Public browsers also present a client certificate
for Vault on port 8200. DC1 browsers connect directly to both services
without a client certificate. After login,
Vault redirects the browser to `https://operator.flux.alwaldend.com/oauth2/callback`.
The Operator exchanges the authorization code with Vault.

See the
[diagram source](docs/network-access.mmd) and [certificate setup](tf/README.md#operator-ingress).

## Git sync

The [FluxInstance chart][instance] configures [Git sync][sync] from the
`master` branch of `alwaldend/src` on Forgejo. The Operator creates a
`GitRepository` and a Flux `Kustomization`, both named `flux-system`
in the `flux-system` namespace. The source fetches the repository over
anonymous HTTPS. The chart supplies a [CA-only Secret][git-ca] for
Forgejo's internal TLS certificate.

The Kustomization reconciles `./infra/flux/sync` **on the Flux cluster**.
Its `kustomization.yaml` starts with an empty resource list. Merge the path
into `master` before [rolling out the instance](tf/README.md#git-sync).
The platform team reviews every input to this build, including any
referenced files outside the directory.

The FluxInstance sets [`--no-remote-bases=true`](https://fluxcd.io/flux/components/kustomize/options/)
on kustomize-controller. Every build must resolve all resources, including
nested bases and components, from its source artifact. Vendor upstream
manifests in `third_party/` and reference local paths. This applies to
both hub and remote deployments.

Keep first-party bases and overlays in [projects/kustomization](../../projects/kustomization/README.md).
Register the remote Flux `Kustomization` and target in the hub resource
list. Its `spec.path` selects the project overlay. Keep the workload
resources out of the hub build.

## Remote cluster authentication

[Harbor](../harbor/tf_setup/README.md#flux-access) is the first registered
target. Its Kubernetes API trusts short-lived tokens from the Flux cluster.
The [Flux setup](tf_setup/README.md#service-account-discovery) opens issuer
discovery to the target node. The [FluxInstance release](tf/README.md#remote-deployment-identities)
owns the `harbor-deployer` ServiceAccount in the hub's `harbor` namespace.
It has no local workload permissions. On the dedicated Harbor cluster,
[`flux_admin = true`](../harbor/tf_setup/README.md#flux-access) gives
that identity `cluster-admin`. The registry deployment is still pending.

Reserve this identity for trusted deployments. Setting `targetNamespace`
does not limit access. To restrict a remote Flux `Kustomization`, create a
scoped ServiceAccount on Harbor in a namespace matching the Kustomization's
namespace on Flux. Configure [impersonation][remote-kustomize] with
`spec.serviceAccountName` and keep that field and the target under platform
control.

For each additional single-node target, add its cluster name to
[deployment-targets.json](deployment-targets.json) and its DNS inventory
to the setup root's Bazel data. The firewall reads the target's
`controlplane1` address. Grant its setup identity read access to the
public issuer record as in the [Harbor AppRole](../harbor/approle/README.md).

## Proposed project deployments to existing clusters

The Helm proposal below is historical. For new deployments, follow the
[Kustomize workflow](../../projects/kustomization/skills/repo-kustomize/SKILL.md).

Each team owns its release inputs in `alwaldend/src`. The platform owns the
Flux resources, deployment identities and permissions on each target.
When a change to `infra/project-a/flux/app/values.yaml` merges into
`master`, central Flux deploys the updated chart to the `applications`
namespace on cluster A. The team needs neither a kubeconfig nor write
access to the Flux cluster.

[![Proposed releases for project A and Harbor. Harbor grants its dedicated Flux deployer administrator access on the destination cluster.](docs/assets/project-deployments.svg)](docs/assets/project-deployments.svg)

1. **Project registration.** Register a target ConfigMap and remote
   `HelmRelease` in the project's namespace through the platform sync root.
   The ConfigMap references the deployment account created by the platform.
2. **Chart updates.** Each `HelmRelease` selects its chart directory from
   the shared GitRepository. This requires cross-namespace source references
   on the Helm controller.
3. **Remote deployment.** The central Helm controller requests a short-lived
   service account token from the Flux cluster for the target API's audience.
   The target verifies the token against the Flux cluster's OIDC issuer and
   uses RBAC to authorize the release. Adding a project to a preconfigured
   cluster requires no Terraform run or downstream Flux installation.

### Register a project

This example assumes the platform has prepared a `target` ConfigMap in the
`project-a` namespace on the Flux cluster.

```yaml
apiVersion: helm.toolkit.fluxcd.io/v2
kind: HelmRelease
metadata:
  name: app
  namespace: project-a
spec:
  interval: 1m
  kubeConfig:
    configMapRef:
      name: target
  targetNamespace: applications
  storageNamespace: applications
  chart:
    spec:
      chart: ./infra/project-a/flux/app
      reconcileStrategy: Revision
      sourceRef:
        kind: GitRepository
        name: flux-system
        namespace: flux-system
```

The Git source contains the files committed to the branch. Package or
publish any required chart dependencies before relying on them in Flux.
With [`Revision`][revision], a new commit on the shared branch can trigger a
chart build even if only another project changed. Helm stores the
release history in the existing `applications` namespace on the remote cluster.
Use Helm dependencies for subcharts. A chart that emits another `HelmRelease`
would send it to the remote API, where it would need its own Flux controller.

### Keep the destination under platform control

- **Git access.** The current [branch rules][branch] require administrator
  approval for project pull requests and restrict merges into `master` to
  administrators. They do not enforce ownership by directory. Before merging,
  check that the team owns every changed path. Require platform review for changes
  to the central sync, its inputs and the deployment permissions. Never
  include project charts in the manifests applied to the Flux cluster.
- **Remote identity.** Configure [remote Helm authentication][remote] with
  `provider: generic`, the target API address, CA and a target-specific
  audience in the platform-owned ConfigMap. Set `data.serviceAccountName`
  to a dedicated service account in `project-a` with no local workload
  permissions. The instance enables object-level workload identity on helm-controller.
  Each target needs the Flux cluster's [OIDC discovery document][discovery]
  and public signing keys. Verify API access, discovery and key rotation
  before onboarding. Accept only the expected issuer, audience and service
  account subject for each project.
- **Flux cluster.** Use admission policy to reject project releases unless
  they reference the assigned `target` ConfigMap. Omitting `spec.kubeConfig`
  selects the local cluster. Give project accounts no rights to modify
  the release, its source or its connection.
- **Restricted targets.** Leave `flux_admin` off. Use a RoleBinding in each
  approved namespace to grant only the required workload permissions and
  access to Secrets for Helm storage. Exclude RBAC changes and cluster-wide grants.
  Enforce restricted Pod Security and keep privileged service accounts and
  unrelated Secrets out of the namespace. Workloads can mount its Secrets.

Central controllers still fetch and render project charts. They share
capacity, so a costly chart can delay reconciliation for other projects.

[instance]: https://github.com/alwaldend/src/blob/master/infra/flux/charts/flux-instance/templates/instance.yaml.tpl
[sync]: https://fluxoperator.dev/docs/instance/sync/
[git-ca]: https://fluxcd.io/flux/components/source/gitrepositories/#https-certificate-authority
[branch]: https://github.com/alwaldend/src/blob/master/infra/forgejo/tf/alwaldend_repos.tf
[discovery]: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/#service-account-issuer-discovery
[revision]: https://fluxcd.io/flux/components/source/helmcharts/#reconcile-strategy
[remote]: https://fluxcd.io/flux/components/helm/helmreleases/#kubeconfig-remote-clusters
[remote-kustomize]: https://fluxcd.io/flux/components/kustomize/kustomizations/#kubeconfig-remote-clusters
