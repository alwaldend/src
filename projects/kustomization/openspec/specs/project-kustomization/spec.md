# Kustomization Specification

## Purpose

Provide in-progress Kubernetes resource definitions for Flux, Traefik, and
cert-manager. This baseline records declared resources at revision
`550d7e79b1f5fdbc2b6017b75178471d6914082f`, observed on 2026-09-08. It does not
assert successful rendering, reconciliation, or a deployed cluster state.

Sources: [project README](../../../README.md),
[Flux source](../../../flux-repo/flux-git-src.yaml),
[Traefik release](../../../traefik/flux/release.yaml),
[Traefik remote resources](../../../traefik/remote/kustomization.yaml),
and [cert-manager release](../../../cert-manager/flux/release.yaml).

## Requirements

### Requirement: Scoped Flux repository source

The Flux GitRepository declaration SHALL select the repository's `master`
branch, refer to the `flux-git-src` credential secret, and include only `infra`
and `projects/kustomization` from the repository through its ignore rules.

#### Scenario: Inspect repository source scope

- **WHEN** the checked-in Flux GitRepository is inspected
- **THEN** its branch, secret reference, and inclusion paths SHALL match the
  declared source scope.

### Requirement: Traefik Gateway API configuration

The Traefik definitions SHALL declare an OCI chart source and HelmRelease that
enable the Kubernetes Gateway provider, disable the Kubernetes Ingress provider,
and configure HTTP redirection to HTTPS with a named TLS certificate secret.

#### Scenario: Inspect gateway configuration

- **WHEN** the Traefik HelmRelease values are inspected
- **THEN** they SHALL enable HTTP and HTTPS gateway listeners and reference
  `traefik-gateway-websecure-tls` for HTTPS termination.

### Requirement: cert-manager reconciliation configuration

The cert-manager definitions SHALL declare an OCI chart source and HelmRelease
with Gateway API support, CRD installation, Helm tests, and drift detection
enabled.

#### Scenario: Inspect certificate controller configuration

- **WHEN** the cert-manager HelmRelease is inspected
- **THEN** its values SHALL enable Gateway API support and CRDs, and its release
  settings SHALL enable tests and drift detection.

### Requirement: Repository Kustomize workflow

The `repo-kustomize` skill SHALL place reusable components in `projects/kustomization/`, cluster bootstrap in `infra/<project>/bootstrap/`, workload overlays in `infra/<project>/kustomization/` and keep upstream manifest pins and source updates in `third_party/`.

#### Scenario: Update a vendored release

- **WHEN** a project adopts a pinned upstream manifest
- **THEN** the guidance uses `http_file` for individual release manifests and `write_source_files` to refresh verified copies in Git
- **AND** the `:update_tests` suite checks every tracked output for drift even when a package starts with a single file
- **AND** the application renders offline with first-party changes kept outside the vendored files

#### Scenario: Inspect a nested Kustomization

- **WHEN** a base or component references a remote input, even at a pinned revision
- **THEN** the skill requires vendoring it through Bazel and using local paths throughout the build

#### Scenario: Deliver credentials

- **WHEN** a workload needs a credential
- **THEN** the skill selects a Vault-backed ExternalSecret on the destination cluster
- **AND** credentials required before that integration can operate are provisioned by Terraform from Vault
- **AND** Git contains only references and each Secret has one owner

#### Scenario: Package a deployment and its shared base

- **WHEN** a cluster-specific deployment consumes a shared base
- **THEN** each Kustomization owns a Bazel package and exposes its manifest inputs to its direct consumers
- **AND** generated inputs have update and freshness targets in their owning package

### Requirement: Flux Operator overlay

The [Flux Operator overlay](../../../flux-operator/kustomization.yaml) SHALL render the local upstream base with the operator image pinned to its Forgejo mirror digest.

#### Scenario: Render the bootstrap operator

- **WHEN** a maintainer builds the overlay offline
- **THEN** it includes the upstream CRDs and operator Deployment in the expected scope
- **AND** the Deployment uses the digest from the operator image inventory
- **AND** it creates no FluxInstance or Secret

### Requirement: Reusable native MetalLB

The MetalLB Kustomization SHALL consume the vendored native base and pin the controller and speaker to Forgejo by digest.

#### Scenario: Render shared MetalLB resources

- **WHEN** the reusable base is built offline
- **THEN** it retains the upstream CRDs, privileged MetalLB namespace and webhook resources without embedding credentials
- **AND** it leaves address allocation and control-plane exceptions to the consuming cluster

### Requirement: Vendored cert-manager installation

The reusable cert-manager Kustomization SHALL render the upstream installation offline with all runtime images pinned to Forgejo digests.

#### Scenario: Render the controller and webhook

- **WHEN** a cluster consumes the reusable base
- **THEN** the certificate APIs, admission webhooks and three controller workloads are present
- **AND** the HTTP-01 solver uses the mirrored image even though the controller selects it through an argument
- **AND** the base leaves issuers and certificates to the cluster

### Requirement: Reusable Traefik Ingress controller

The Traefik base SHALL use the native Kubernetes Ingress provider and a digest-pinned Forgejo image.

#### Scenario: Render the controller offline

- **WHEN** a cluster consumes the base
- **THEN** only HTTPS on TCP 443 reaches the non-root controller through the LoadBalancer Service
- **AND** the installation requests neither host ports nor NodePorts
- **AND** discovery of namespaced resources requires explicit RoleBindings and the ingress class is non-default

### Requirement: Reusable External Secrets installation

The External Secrets base SHALL render the release offline with digest-pinned images and consistent webhook references.

#### Scenario: Render the base

- **WHEN** the base is rendered
- **THEN** all three deployments use the same mirrored index
- **AND** the webhook, certificate controller and validation clients agree on the Service namespace
