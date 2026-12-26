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

### Requirement: MetalLB layer 2 address pool

The shared chart SHALL create one opt-in IPAddressPool for named workload
namespaces and an L2Advertisement selecting only that pool.

#### Scenario: Configure a dedicated pool

- **WHEN** an installer supplies reserved addresses and eligible namespaces
- **THEN** the pool and advertisement share the release namespace and full name
- **AND** the pool disables automatic assignment and limits allocation to those namespaces
- **AND** the advertisement references only that pool

#### Scenario: Reject incomplete pool configuration

- **WHEN** an address or namespace list is missing, empty or contains blank entries
- **THEN** the chart fails to render

### Requirement: Privileged workload namespace

The shared chart SHALL create one explicitly named namespace with privileged
Pod Security enforcement and retain it on release removal.

#### Scenario: Prepare a workload namespace

- **WHEN** an administrator renders the chart with a dedicated target
- **THEN** the only resource is the requested Namespace with privileged enforcement
- **AND** audit and warning defaults are unchanged
- **AND** the namespace has the Helm keep annotation

#### Scenario: Reject an unsafe target

- **WHEN** the target is missing, invalid, `default`, prefixed with `kube-` or the release namespace
- **THEN** rendering fails
