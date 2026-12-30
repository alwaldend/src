---
name: repo-helm
description: >-
  Maintain existing Helm charts, shared templates, Bazel packaging and
  releases. Helm is deprecated in this repository. Use repo-kustomize for
  new deployments with vendored manifests.
---

# Maintain existing Helm charts

**Helm is deprecated for new deployments.** Follow `repo-kustomize` for
Kustomize with vendored manifests. Avoid new charts, Flux `HelmRelease`
objects and Terraform `helm_release` resources, even when a chart is
already available.

Use the procedures below for existing consumers. Keep release ownership,
names and namespaces stable. A maintenance request does not authorize
migration or removal.

## Choose the owner and names

Prefix every first-party chart name with `alwaldend-`. Leave upstream names intact.
Name shared charts in `projects/helm_charts/charts/<chart>` as
`alwaldend-<chart>`. For example, the default library is `alwaldend-default`.
Use the same name for the archive root and in consumer dependencies.

Preserve the paths of existing release-specific charts.
Keep reusable component charts in `infra/<owner>/charts/<chart>`, even
when a different Terraform root installs them. Name them
`alwaldend-infra-<owner>-<chart>`. Keep the full chart basename, even
when it repeats the owner. For example, `infra/ingress/charts/traefik-discovery`
becomes `alwaldend-infra-ingress-traefik-discovery`.

Omit internal path segments such as `charts`, `tf` and `internal` unless they
serve a purpose, such as distinguishing otherwise identical names. Document
the reason for exceptions. Keep the chart version in `Chart.yaml` and bump
it for a changed release payload.

The installer chooses the namespace. Use `.Release.Namespace` for namespaced
objects and ServiceAccount subjects. Use `alwaldend.v1.fullname` for singleton
resources and append distinct suffixes for multiple objects of one kind.
The full name follows `helm create` and supports `nameOverride` and
`fullnameOverride`. For a single account, use `alwaldend.v1.serviceAccountName`
with the chart root and configure `serviceAccount.create` and `serviceAccount.name`.
Build references with the same helpers as the referenced objects. For
chart moves, preserve the Terraform address, release name and namespace
unless a migration is requested. Compare rendered names, selectors and
bindings before and after the move.

## Reuse the default library

Read `projects/helm_charts/README.md` and the example in its render test. Use the default
library's versioned helpers for names, metadata and selector labels.
Pass the root context inside loops. Keep chart versions out of selectors.
Keep RBAC rules with the component that needs them. For example, the
ingress chart owns Traefik discovery permissions. Use the same release
context for ServiceAccount names and RoleBinding subjects.
Review Secret access and never silently broaden scope to a cluster role.

Keep reusable defaults in `values.yaml`. Validate configurable lists and
rules with `values.schema.json`. Pass installation-specific overrides only.
Do not place credentials in chart files or render live secrets for tests.

## Package and install

Load the chart macros from `//tools/helm/rules:al_helm_chart.bzl` in the
owner's BUILD file. Follow `al-bazel` and `repo-bazel`.

- Use `al_helm_chart_package` for libraries and packaged applications.
  Set `chart_dir` to the package-relative directory and `chart_name` to
  the name in Chart.yaml. The directory basename determines the archive
  filename. For example, `charts/traefik-discovery` produces `traefik-discovery.tgz`
  in `infra/ingress/BUILD.bazel`.
- Declare each dependency's name and version in Chart.yaml and pass its
  packaged target in `deps`. For the default library use
  `deps = ["//projects/helm_charts:default"]`. The macro uses `al_helm_chart`
  to place `charts/default.tgz` inside the archive for offline use.
- Use `al_helm_chart_source` when Terraform reads a dependency-free chart
  directory directly.

Include the chart target and its Chart.yaml in both runtime and test data
for the installing Terraform root. The source target already includes
Chart.yaml. Set `helm_release.chart` relative to `path.module` and read the
version from Chart.yaml. Preserve existing archive and directory paths.
For infrastructure operations follow `repo-infra`. Rendering does not
authorize deployment.

## Validate

Run `bazel test //projects/helm_charts:render_test` for shared charts.
Use the pinned `//tools/helm` to lint and template the exact release input.
Check representative values, two release names in one namespace, defaults
and invalid inputs.
Check generated references, permissions and dependency contents.
Use absolute paths to workspace files when passing them to Bazel-run tools.
