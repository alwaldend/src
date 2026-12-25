## ADDED Requirements

### Requirement: First-party chart names

First-party charts SHALL use the `alwaldend-` prefix. Component charts
SHALL include the owner path and complete chart basename, omitting internal
directories unless a documented reason requires them.

Charts in `projects/helm_charts/charts/<chart>` SHALL use `alwaldend-<chart>`
as the Helm chart name and archive root.

#### Scenario: Consume the default library

- **WHEN** a chart declares a dependency on `alwaldend-default`
- **THEN** Helm resolves the bundled default library offline
