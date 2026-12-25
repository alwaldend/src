---
title: flux
date: 2026-06-29
description: Flux cluster bootstrap and workload deployment
tags:
  - flux
  - dns
  - vault
---

The [Talos control plane and worker](tf_setup/README.md) run on XCP-ng. During Kubernetes
bootstrap, Talos installs the cluster administrator binding for the Flux
deployment AppRole's Vault group. The [workload root](tf/README.md)
then installs Flux through the private Kubernetes API.

- [DNS](dns/README.md) manages the Flux host and Operator ingress records.
- [AppRole](approle/README.md) manages the Vault identity used for DNS, Xen
  Orchestra login, workload authentication, and Terraform state.

## Architecture

The Kubernetes API server, scheduler, controller manager, and etcd run on
`controlplane1`. The kubelet on `worker1` registers with the API server and
runs the Flux pods assigned to it.

Helm installs the Flux Operator and creates the `flux` FluxInstance through
the private Kubernetes API. The Operator watches that resource and reconciles
the Flux controller deployments. Each arrow starts at the component taking
the named action.

[![Kubernetes node placement and Flux deployment, reconciliation, and LAN access](docs/assets/architecture.svg)](docs/assets/architecture.svg)

## Operator network access

Open [Flux Status](https://operator.flux.alwaldend.com) from either network.
[Split DNS](../ingress/README.md#split-dns) resolves `ingress.alwaldend.com`
to the public or DC1 gateway. Both gateways
verify the worker certificate against `operator.flux.alwaldend.com`.

[![Public and DC1 browser routes to the Flux Operator and Vault](docs/assets/network-access.svg)](docs/assets/network-access.svg)

The public browser presents a client certificate for both Flux on port 443
and Vault on port 8200. DC1 browsers connect directly to Vault. After login,
Vault redirects the browser to `https://operator.flux.alwaldend.com/oauth2/callback`.
The Operator exchanges the authorization code with Vault.

See the
[diagram source](docs/network-access.mmd) and [certificate setup](tf/README.md#operator-ingress).

## Proposed project deployments to existing clusters

Each team owns its Helm chart in `alwaldend/src`. The platform owns the
Flux resources, deployment identities and permissions on each target.
When a change to `projects/project-a/deploy/values.yaml` merges into
`master`, central Flux deploys the updated chart to the `applications`
namespace on cluster A. The team needs neither a kubeconfig nor write
access to the Flux cluster.

[![Vault authenticates Forgejo users and Terraform. The Flux Operator sets up a sync of platform manifests from master. Each project's HelmRelease selects its team's chart from the same branch and deploys to its cluster using a separate service account identity.](docs/assets/project-deployments.svg)](docs/assets/project-deployments.svg)

1. **Bootstrap.** The [Terraform workload root](tf/README.md) uses a Vault
   OIDC token and the cluster CA from Vault to install the Flux Operator and
   FluxInstance. The current [template][instance] has no Git sync. Configure
   [FluxInstance sync][sync] once for `alwaldend/src` on `master`, with
   `infra/flux/sync/` as the path.
2. **Project registration.** The Operator creates a `GitRepository` and a
   `Kustomization` that applies only the platform manifests under
   `infra/flux/sync/` to the central cluster. In each project's namespace,
   these manifests define a `GitRepository`, a `HelmRelease`, a target
   ConfigMap and a service account.
3. **Chart updates.** Teams sign in to Forgejo with Vault OIDC and submit
   changes under `projects/<project>/deploy/`. Both project sources fetch
   the same branch. Each `HelmRelease` selects its chart directory.
4. **Remote deployment.** The central Helm controller requests a short-lived
   service account token from the Flux cluster for the target API's audience.
   The target verifies the token against the Flux cluster's OIDC issuer and
   uses RBAC to authorize the release. Adding a project to a preconfigured
   cluster requires no Terraform run or downstream Flux installation.

### Register a project

This example shows the source and release for project A. It assumes the
platform has prepared a read-only `git-readonly` Secret and a `target`
ConfigMap in the `project-a` namespace on the Flux cluster.

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: app
  namespace: project-a
spec:
  interval: 1m
  url: https://forgejo.alwaldend.com/alwaldend/src.git
  ref:
    branch: master
  secretRef:
    name: git-readonly
---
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
      chart: ./projects/project-a/deploy
      reconcileStrategy: Revision
      sourceRef:
        kind: GitRepository
        name: app
```

Each chart directory contains `Chart.yaml`, `values.yaml` and `templates/`.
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
  permissions. Enable object-level workload identity on helm-controller.
  Each target needs the Flux cluster's [OIDC discovery document][discovery]
  and public signing keys. The [current API rules](tf_setup/README.md)
  restrict access to these endpoints. Verify discovery and key rotation
  before onboarding. Accept only the expected issuer, audience and service
  account subject for each project.
- **Flux cluster.** Use admission policy to reject project releases unless
  they reference the assigned `target` ConfigMap. Omitting `spec.kubeConfig`
  selects the local cluster. Give project accounts no rights to modify
  the release, its source or its connection.
- **Target cluster.** Bind the authenticated project identity to a Role in
  `applications` that permits only the required workload resources and
  Secrets for Helm storage. Exclude RBAC changes and cluster-wide grants.
  Enforce restricted Pod Security and keep privileged service accounts and
  unrelated Secrets out of the namespace. Workloads can mount its Secrets.

Central controllers still fetch and render project charts. They share
capacity, so a costly chart can delay reconciliation for other projects.

[instance]: https://github.com/alwaldend/src/blob/master/infra/flux/charts/flux-instance/templates/instance.yaml.tpl
[sync]: https://fluxoperator.dev/docs/instance/sync/
[branch]: https://github.com/alwaldend/src/blob/master/infra/forgejo/tf/alwaldend_repos.tf
[discovery]: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/#service-account-issuer-discovery
[revision]: https://fluxcd.io/flux/components/source/helmcharts/#reconcile-strategy
[remote]: https://fluxcd.io/flux/components/helm/helmreleases/#kubeconfig-remote-clusters

## In-place Talos upgrades

The [upgrade command](tf_setup/README.md#upgrade-talos-in-place) checks
both nodes before changing either. With `--apply`, each outdated node
pulls the same Xen-enabled installer from Forgejo by digest. The VMs
and their disks stay in place.

[![Local installer publication, Talos preflight checks and sequential upgrades of controlplane1 and worker1](docs/assets/talos-upgrade.svg)](docs/assets/talos-upgrade.svg)

The command skips nodes already at the target version and stops on any
failed check. Schedule downtime and verify an etcd snapshot before applying.
