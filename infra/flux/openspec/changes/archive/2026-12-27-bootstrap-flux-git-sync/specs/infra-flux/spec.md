## ADDED Requirements

### Requirement: Bootstrap platform Git sync

The FluxInstance SHALL request synchronization of `infra/flux/sync` from
`refs/heads/master` of `https://forgejo.alwaldend.com/alwaldend/src.git`.
Its release SHALL supply the internal server CA through a Secret containing
only `ca.crt` in the instance namespace.

#### Scenario: Bootstrap without registered targets

- **WHEN** the FluxInstance release renders without remote deployment accounts
- **THEN** it still configures Git sync and references its own CA Secret
- **AND** the Operator owns the GitRepository and Flux Kustomization
- **AND** the platform root selects hub manifests through an explicit Kustomize resources list

#### Scenario: Register a remote target

- **WHEN** a caller supplies a deployment target
- **THEN** the instance keeps the same Git sync and Helm workload identity configuration
- **AND** registration alone installs no project workload
