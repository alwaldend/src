# dockerhub-repositories Specification

## Purpose

Terraform manages the Docker Hub repository catalog and separates image upload
access from administrative credentials.

## Requirements

### Requirement: Manage declared Docker Hub repositories

The component SHALL default to public visibility, declare blender, base_ubuntu, infra_comfyui and infra_llama in alwaldend and limit operations to declared repositories.

#### Scenario: Private repository requested

- **WHEN** a repository explicitly requests private visibility
- **THEN** the plan marks it private

#### Scenario: Preview detects drift

- **WHEN** a preview finds a changed description
- **THEN** it reports the difference without changing Docker Hub

#### Scenario: Repository configuration

- **WHEN** an operator adds a repository to `infra/docker/config.json`
- **THEN** Terraform plans it using its name as the resource key and rejects unknown settings

### Requirement: Isolate image upload access

The Docker writers group SHALL grant read access only to the component's writer credential.

#### Scenario: An image publisher uses the group policy

- **WHEN** a publisher receives the writers group policy
- **THEN** the policy permits reading the writer record without granting access to administrator credentials or state

#### Scenario: Images publisher

- **WHEN** the Docker writers group is planned
- **THEN** the Images AppRole entity is its only member
