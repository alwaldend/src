## ADDED Requirements

### Requirement: Local Kustomize inputs

The FluxInstance SHALL configure kustomize-controller to require all Kustomize resources to come from the selected source artifact, regardless of registered deployment targets.

#### Scenario: An overlay references a remote base

- **WHEN** a Kustomization references an external URL or Git base, even at a pinned revision
- **THEN** the controller rejects the build
- **AND** the platform can still fetch its configured Git source and use vendored resources from that artifact
