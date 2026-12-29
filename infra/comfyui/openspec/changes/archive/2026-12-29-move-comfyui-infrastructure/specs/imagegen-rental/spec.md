## MODIFIED Requirements

### Requirement: Imagegen rental

The implementation SHALL provide `infra/comfyui/tf_setup` with a generated
login persisted in Vault before a paid rental is created. It SHALL authenticate
with its dedicated `src_infra_comfyui` AppRole and use only that role's fresh
KV and state namespace. The existing team root SHALL issue a dedicated key and
write it to the component's `vastai` entry through an exact-path policy. The
component SHALL NOT use the personal user backend or team operator seed.
The rental SHALL use the versioned Docker Hub worker from the image release, at least
32 GiB VRAM, verified datacenter hosts and a USD 1/hour default ceiling. Only
the explicitly selected high-memory preset SHALL use its separate ceiling. Offline
validation SHALL NOT rent capacity or deploy the new role, policies or keys.

#### Scenario: Authorized configuration

- **WHEN** an operator supplies valid reviewed configuration
- **THEN** the declared behavior SHALL be available through repository-owned targets

#### Scenario: Offline validation

- **WHEN** validation runs without live credentials
- **THEN** it SHALL NOT rent capacity or write live secrets

### Requirement: Independent lifecycle

The rental root SHALL use `src_infra_comfyui/tf_backend/setup` and SHALL NOT
import legacy state or credentials. Destroying the managed login and
delivered API-key entries SHALL delete all versions of those entries.
Protected historical Terraform state is outside that guarantee.

#### Scenario: Independent teardown

- **WHEN** an operator destroys the rental through its owning Terraform root
- **THEN** the managed web login is removed and the shared team and operator seed remain

#### Scenario: Fresh configuration delivery

- **WHEN** rental configuration is published
- **THEN** new AppRole, policy, key and rental deployment SHALL remain separate from source validation
