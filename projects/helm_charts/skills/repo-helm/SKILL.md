---
name: repo-helm
description: >-
  Author, package, render and integrate first-party Helm charts, shared
  templates and release-scoped Kubernetes RBAC in this repository. Use for
  Chart.yaml, values, library dependencies and Terraform helm_release work.
---

# Work with Helm charts

## Choose the owner and names

Prefix every first-party chart name with `alwaldend-`. Leave upstream names intact.
Name shared charts in `projects/helm_charts/charts/<chart>` as
`alwaldend-<chart>`. For example, the default library is `alwaldend-default`.
Use the same name for the archive root and in consumer dependencies.

Keep component-specific charts in `infra/<owner>/charts/<chart>`, even
when a different Terraform root installs them. Name them
`alwaldend-infra-<owner>-<chart>`. Keep the full chart basename, even
when it repeats the owner. For example, `infra/flux/charts/flux-instance`
becomes `alwaldend-infra-flux-flux-instance`.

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

Use the repository's pinned `//tools/helm` and follow `al-bazel` and
`repo-bazel`. For a library dependency, declare its chart name and version
in the parent Chart.yaml. Use `pkg_files` with
`srcs = ["//projects/helm_charts:default"]` and `prefix = "charts"` to
include the library archive in the consumer's `pkg_tar` target.
Render the assembled archive offline. No dependency download or
separate installation of the library is needed.

Expose the complete chart through an owner-side Bazel target. Include it
in both runtime and test data for the installing Terraform root. Point
`helm_release.chart` at the packaged archive relative to `path.module`.
For a dependency-free source chart, a filegroup containing the metadata,
templates, defaults and schema also works. Point the release at the
directory and read the version from Chart.yaml. For infrastructure
operations follow `repo-infra`. Rendering does not authorize deployment.

## Validate

Run `bazel test //projects/helm_charts:render_test` for shared charts.
For consumers, lint and template the exact package using representative
values, two release names in one namespace, defaults and invalid inputs.
Check generated references, permissions and dependency contents.
Use absolute paths to workspace files when passing them to Bazel-run tools.
