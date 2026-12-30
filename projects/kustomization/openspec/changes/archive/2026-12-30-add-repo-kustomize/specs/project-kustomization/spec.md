## ADDED Requirements

### Requirement: Repository Kustomize workflow

The `repo-kustomize` skill SHALL place first-party bases and overlays in `projects/kustomization/` and keep upstream manifest pins and source updates in `third_party/`.

#### Scenario: Update a vendored release

- **WHEN** a project adopts a pinned upstream manifest
- **THEN** the guidance uses Bazel to verify and refresh a checked-in copy and tests it for drift
- **AND** the application renders offline with first-party changes kept outside that copy

#### Scenario: Inspect a nested Kustomization

- **WHEN** a base or component references a remote input, even at a pinned revision
- **THEN** the skill requires vendoring it through Bazel and using local paths throughout the build

#### Scenario: Deliver credentials

- **WHEN** a workload needs a credential
- **THEN** the skill selects a Vault-backed ExternalSecret on the destination cluster
- **AND** credentials required before that integration can operate are provisioned by Terraform from Vault
- **AND** Git contains only references and each Secret has one owner
