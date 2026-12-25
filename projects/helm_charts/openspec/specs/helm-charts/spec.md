# Helm charts

## Purpose

Share release-scoped Kubernetes templates across first-party charts.

## Requirements

### Requirement: Offline release helpers

Bazel SHALL package the shared name and label templates as a Helm library
without application resources.

#### Scenario: Use a consuming chart

- **WHEN** a consumer renders the six default helpers with the same inputs as Helm's scaffold
- **THEN** names, chart labels, selectors and service account selection match the scaffold

### Requirement: First-party chart names

First-party charts SHALL use the `alwaldend-` prefix. Component charts
SHALL include the owner path and complete chart basename, omitting internal
directories unless a documented reason requires them.

Charts in `projects/helm_charts/charts/<chart>` SHALL use `alwaldend-<chart>`
as the Helm chart name and archive root.

#### Scenario: Consume the default library

- **WHEN** a chart declares a dependency on `alwaldend-default`
- **THEN** Helm resolves the bundled default library offline
