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

## Proposed project deployments to existing clusters

Each project owns a Helm chart in its Forgejo repository. After onboarding,
the team deploys by merging a change to the watched branch. For example,
changing the image tag in `deploy/values.yaml` upgrades the application on
the project's cluster. The team needs no kubeconfig or write access to the
Flux cluster.

Terraform bootstraps central Flux. The current [FluxInstance template][instance]
has no Git sync configured. To adopt this model, configure
[FluxInstance sync][sync] once against a protected platform repository.
Only platform maintainers can change this repository. Keep project charts
outside this local sync. Adding a project requires no Terraform run or Flux
installation on the target cluster.

### Register a project

In the platform repository, declare one `GitRepository` and one `HelmRelease`
per project. Both live on the Flux cluster. This example assumes a dedicated
`project-a` namespace with a read-only Git credential in the `git-readonly`
Secret and a `target` ConfigMap for the project's remote API.

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: app
  namespace: project-a
spec:
  interval: 1m
  url: https://forgejo.alwaldend.com/project-a/app.git
  ref:
    branch: main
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
      chart: ./deploy
      reconcileStrategy: Revision
      sourceRef:
        kind: GitRepository
        name: app
```

The project keeps `Chart.yaml`, `values.yaml` and `templates/` under `deploy/`.
With [`Revision`][revision], Flux builds the chart on a new Git revision even
when the chart version stays the same. Helm installs the chart and stores its
release history in the existing `applications` namespace on the remote cluster.
Use Helm dependencies for subcharts. A chart that emits another `HelmRelease`
would send it to the remote API, where it would need its own Flux controller.

### Keep the destination under platform control

- **Git access.** Accounts sign in to Forgejo through Vault OIDC. Allow only
  the project's deployers to push or merge to the watched branch. The
  [shared developer team][team] has write access across the organization.
  A directory in a shared branch cannot isolate projects.
- **Remote identity.** Configure [remote Helm authentication][remote] with
  `provider: generic`, the target API address, CA and a target-specific
  audience in the platform-owned ConfigMap. Set `data.serviceAccountName`
  to a dedicated service account in `project-a` with no local workload
  permissions. Enable object-level workload identity on helm-controller.
  The target API must trust the Flux cluster's service account issuer and
  validate the audience.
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

[instance]: https://github.com/alwaldend/src/blob/master/infra/flux/tf/flux-instance/templates/instance.yaml.tpl
[sync]: https://fluxoperator.dev/docs/instance/sync/
[team]: https://github.com/alwaldend/src/blob/master/infra/forgejo/tf/alwaldend_teams.tf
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
