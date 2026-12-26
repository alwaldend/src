## ADDED Requirements

### Requirement: Traefik HTTPS host port

The shared Traefik host port chart SHALL package the pinned upstream
chart and a namespace-scoped admission policy in one Helm release.

#### Scenario: Render the chart offline

- **WHEN** an installer selects a release name and namespace
- **THEN** the release runs non-root Traefik as a DaemonSet with one TCP host port and a ClusterIP Service
- **AND** the current pod releases its port before a replacement starts

#### Scenario: Bind the pod policy

- **WHEN** the same release name is installed in different namespaces
- **THEN** the admission policies and bindings have distinct names
- **AND** each binding limits the host port exception to its own namespace and HTTPS mapping
