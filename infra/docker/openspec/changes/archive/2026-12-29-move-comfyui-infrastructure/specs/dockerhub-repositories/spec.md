## MODIFIED Requirements

### Requirement: Manage declared Docker Hub repositories

The component SHALL default to public visibility, declare blender, base_ubuntu, infra_comfyui, infra_llama and infra_image_gen in alwaldend and limit operations to declared repositories.

#### Scenario: Private repository requested

- **WHEN** a repository explicitly requests private visibility
- **THEN** the plan marks it private

#### Scenario: Preview detects drift

- **WHEN** a preview finds a changed description
- **THEN** it reports the difference without changing Docker Hub

#### Scenario: Repository configuration

- **WHEN** an operator adds a repository to `infra/docker/config.json`
- **THEN** Terraform plans it using its name as the resource key and rejects unknown settings
