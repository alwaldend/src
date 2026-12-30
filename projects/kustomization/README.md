---
title: Kustomization
description: Kubernetes resources for Flux, Traefik, and cert-manager
statuses:
  - maintenance
languages:
  - kustomization
tags:
  - k8s
  - flux
---

This project owns reusable Kustomize components. Each component has a
Bazel package with a `:manifests` target. The infrastructure project owns
its bootstrap in `infra/<project>/bootstrap/` and workload overlays in
`infra/<project>/kustomization/`. Follow
[`repo-kustomize`](skills/repo-kustomize/SKILL.md) for Bazel vendoring,
Vault-backed secrets and offline checks. The [Flux cluster](../../infra/flux/README.md#git-sync)
uses a separate path for platform sync.

## Flux Operator

The [operator overlay](flux-operator/kustomization.yaml) uses the
[vendored base](../../third_party/io_controlplane_flux_operator/README.md)
and pins the Forgejo image by digest. It retains the upstream CRDs and
`cluster-admin` binding.

Render the overlay offline and check the upstream tag and mirror digest
against the [image inventory](../../infra/images/defs/flux_operator/images.json).

```sh
bazel run //tools/kubectl -- kustomize "$PWD/projects/kustomization/flux-operator"
bazel test //infra/images/defs/flux_operator:inventory_test
```

## MetalLB

The [MetalLB overlay](metallb/kustomization.yaml) uses the
[vendored native manifest](../../third_party/io_metallb_metallb/README.md)
and pins both Forgejo images to the [mirror inventory](../../infra/images/defs/metallb/images.json).
It includes the privileged namespace, CRDs, RBAC, admission webhook,
controller and speaker. The controller populates the empty webhook
certificate Secret at runtime. No key material is checked in.

Keep the speaker's node policy and the address pool with the consuming
cluster. See the [single-node Flux installation](../../infra/flux/README.md#metallb).

## cert-manager

The [cert-manager base](cert-manager/kustomization.yaml) installs the
[vendored release](../../third_party/io_cert_manager_cert_manager/README.md).
It pins the controller, webhook, CA injector and HTTP-01 solver to the
[Forgejo image inventory](../../infra/images/defs/cert_manager/images.json).
The solver image is a controller argument. Check its position and upstream
value when updating the release.

Keep trust settings and issuers with the cluster. See the
[Flux installation](../../infra/flux/README.md#cert-manager).

## External Secrets

The [External Secrets base](external-secrets/kustomization.yaml) installs
the [upstream release](../../third_party/io_external_secrets_external_secrets/README.md)
in `external-secrets`. It updates the webhook DNS name and the certificate
controller's namespace arguments. The certificate controller can manage
only its named webhook Secret. All three deployments use the same
[Forgejo image](../../infra/images/defs/external_secrets/images.json).

The upstream main controller has cluster-wide access by default. Scope
its watch and role binding together when installing for a single namespace.
The [Flux overlay](../../infra/flux/kustomization/external-secrets/kustomization.yaml)
also restricts TokenRequest to one service account.

## Traefik

The [Traefik base](traefik/kustomization.yaml) defines the Kubernetes
Ingress controller locally and pins the [Forgejo image](../../infra/images/defs/traefik/images.json)
by digest. The [Service](traefik/resources.yaml) forwards HTTPS on port 443
to the [non-root controller](traefik/controller.yaml) on 8443. Pod health
checks use port 9000. Routes select the `traefik` IngressClass explicitly.
No Traefik CRDs are needed.

The base watches only its own namespace. To add another namespace, extend
`WATCH_NAMESPACES` and bind the `traefik-ingress-controller` role there.
That role can read Secrets. The cluster-wide grant only reads Nodes and
IngressClasses. The [Flux overlay](../../infra/flux/kustomization/traefik/kustomization.yaml)
shows the additional binding and MetalLB pool selection.

## Server CA

The [server CA base](alwaldend-server-ca/kustomization.yaml) generates an
`alwaldend-server-ca` ConfigMap containing the public server CA bundle.
Include the base in an overlay and set the namespace there.

Kustomize reads files within the base directory. After refreshing the
[public certificate](../../data/ssl/alwaldend.com/README.md#server-certificate-ca),
refresh the local copy and check it for drift.

```sh
bazel run //projects/kustomization/alwaldend-server-ca:update
bazel test //projects/kustomization/alwaldend-server-ca:update_tests
```

The [Flux bootstrap](../../infra/flux/bootstrap/kustomization.yaml)
shows how to include this base. Its [Bazel package](../../infra/flux/bootstrap/BUILD.bazel)
depends on `//projects/kustomization/alwaldend-server-ca:manifests`.

## Legacy examples

The `flux-repo` example and the old `flux/` and `remote/` examples under
`traefik/` and `cert-manager/` are incomplete.
Their Helm releases and source filters predate this workflow.

## Links

- Docs: https://fluxcd.io/flux/components/kustomize/kustomizations/
