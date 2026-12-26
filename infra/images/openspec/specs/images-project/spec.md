# images-project Specification

## Purpose

Establish a repository home and a Vault identity for infrastructure image
builds and publishing.

## Requirements

### Requirement: Image project discovery

The repository SHALL expose `infra/images` in the Infra documentation index.

#### Scenario: An operator browses infrastructure projects

- **WHEN** the documentation site is built
- **THEN** the Infra index links to the Images project and shows its description

### Requirement: Dedicated Vault identity

The project SHALL use the `src_infra_images` AppRole, managed through a
standalone Terraform root with its own Vault HTTP state path.

#### Scenario: An operator selects the Images configuration

- **WHEN** a command uses the project's Vault authentication
- **THEN** the configuration selects `src_infra_images` with the shared
  AppRole module's standard KV access
