## MODIFIED Requirements

### Requirement: Imagegen rental

The implementation SHALL provide `infra/image_gen/tf_setup` with a generated
login persisted in Vault before a paid rental is created. It SHALL authenticate
with its dedicated `src_infra_image_gen` AppRole and use only that role's fresh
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

### Requirement: Rental-owned default checkpoint

The component SHALL generate `config.json` from `deployment.json` and the shared
ComfyUI model catalog. Terraform SHALL consume the image, login name, model selection
and hardware settings. The image worker SHALL use the selected model profile, with
chroma-hd, juggernaut, flux, flux2-dev and qwen among the available profiles.
The selected chroma-hd profile SHALL use the
previously approved full Chroma1-HD checkpoint at revision
0e0c60ece1e82b17cb7f77342d765ba5024c40c0 with its existing FP16 T5 and FLUX VAE
pins. Juggernaut SHALL retain its previously approved all-in-one checkpoint.
The other listed profiles SHALL retain their publisher-pinned bundles.
The shared modules SHALL remain model-configurable.

#### Scenario: Default rental configuration

- **WHEN** the committed model profile is selected
- **THEN** the worker SHALL install the selected profile's models, LoRAs, nodes and complete workflow catalog in native ComfyUI directories before declaring the application profile ready

#### Scenario: Explicit model selection

- **WHEN** the component generates the installation configuration
- **THEN** each profile's downloads SHALL come from its registered components and extra downloads
- **AND** a profile with `download_models` set to false SHALL have an empty download list

### Requirement: CLI and model authentication

The component SHALL expose a ComfyUI CLI target that uses the current Terraform
HTTPS output by default and reads its Vault web login. For gated Flux downloads,
the rental bootstrap SHALL receive a scoped Hugging Face token
from the component's own Vault namespace through Terraform. The operator or external
infrastructure code supplies this token.
This component SHALL only read that entry and SHALL NOT create, rotate or delete it.
No Vault or Vast account token SHALL be passed to the rental.

#### Scenario: Missing model access

- **WHEN** the publisher has not granted the token download access
- **THEN** the operator SHALL verify publisher access before starting a paid rental

### Requirement: Separate application installation

Terraform SHALL own rental creation and exposure. The image SHALL use the configured workspace.
The versioned worker SHALL include the runtime, node sources, locked packages,
profile catalog, workflow files and auxiliary assets. It SHALL download only
the selected weights, enable only the selected nodes and preserve user edits
on restart. No post-rental configuration stage SHALL be required.
Traefik SHALL verify Basic credentials for HTTPS and WebSocket requests and
strip the Authorization header. The launch command SHALL contain a bcrypt
hash in place of the web password.

#### Scenario: Start a fresh worker

- **WHEN** a rental starts with a registered profile
- **THEN** the worker SHALL serve authenticated HTTPS only after the selected nodes load
- **AND** missing required assets or credentials SHALL prevent readiness

#### Scenario: Update a retained installation

- **WHEN** an operator wants to switch the worker release or profile
- **THEN** Terraform SHALL surface replacement in the rental plan so files can be exported first
