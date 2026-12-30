## ADDED Requirements

### Requirement: Guide new Kubernetes deployments with vendored manifests

Repository routing SHALL direct new Kubernetes deployments to `repo-kustomize` and remote Flux registration to `repo-infra`. The Helm skill SHALL identify Helm as deprecated and retain maintenance guidance for existing deployments.

#### Scenario: Deploy an upstream project through central Flux

- **WHEN** a project needs a new application on a remote cluster
- **THEN** the guidance uses a project overlay over pinned manifests available in Git
- **AND** the platform owns the remote Flux Kustomization and target connection
- **AND** the guidance checks the hub and application outputs separately

#### Scenario: Maintain an existing Helm deployment

- **WHEN** a maintainer requests a fix to a chart already in use
- **THEN** the guidance keeps the existing owner and release identity unless migration is requested
