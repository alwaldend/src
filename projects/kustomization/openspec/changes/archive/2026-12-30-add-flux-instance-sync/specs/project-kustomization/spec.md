## MODIFIED Requirements

### Requirement: Repository Kustomize workflow

The `repo-kustomize` skill SHALL place reusable components in `projects/kustomization/`, cluster bootstrap in `infra/<project>/bootstrap/`, workload overlays in `infra/<project>/kustomization/` and keep upstream manifest pins and source updates in `third_party/`.

#### Scenario: Update a vendored release

- **WHEN** a project adopts a pinned upstream manifest
- **THEN** the guidance uses `http_file` for individual release manifests and `write_source_files` to refresh verified copies in Git
- **AND** the `:update_tests` suite checks every tracked output for drift even when a package starts with a single file
- **AND** the application renders offline with first-party changes kept outside the vendored files

#### Scenario: Inspect a nested Kustomization

- **WHEN** a base or component references a remote input, even at a pinned revision
- **THEN** the skill requires vendoring it through Bazel and using local paths throughout the build

#### Scenario: Deliver credentials

- **WHEN** a workload needs a credential
- **THEN** the skill selects a Vault-backed ExternalSecret on the destination cluster
- **AND** credentials required before that integration can operate are provisioned by Terraform from Vault
- **AND** Git contains only references and each Secret has one owner

#### Scenario: Package a deployment and its shared base

- **WHEN** a cluster-specific deployment consumes a shared base
- **THEN** each Kustomization owns a Bazel package and exposes its manifest inputs to its direct consumers
- **AND** generated inputs have update and freshness targets in their owning package
