# imagegen-rental Specification

## Purpose

The image generation rental combines dedicated credentials and Terraform state
with selectable hardware, models and ComfyUI workflows.

## Requirements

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

### Requirement: Native reference-conditioned generation

The rental SHALL supply native SDXL text-to-image, img2img and prompt-sequence
and approved RES4LYF style-reference workflows for Juggernaut, plus one-reference and separate character/style
workflows for Flux/Qwen. The Flux/Qwen profiles SHALL provide native reference
latents. Qwen SHALL also retain vision-language conditioning, index_timestep_zero,
flow shift and CFG normalization. Flux SHALL use the Base native
schedule with 50 steps, CFG 4, an encoded empty negative prompt and fresh latent noise.
The listed profiles SHALL enable the dependency-free first-party prompt sequence node.
Chroma1-HD and Juggernaut SHALL additionally restore the previously approved RES4LYF revision
and its exact locked Python requirements. Source and validation fixtures SHALL contain only neutral content.

#### Scenario: Default native workflows

- **WHEN** the model bundle and workflow documents finish provisioning
- **THEN** the saved workflow library SHALL contain its configured graphs with matching model filenames and model-appropriate prompts

#### Scenario: Meaningful reference and prompt behavior

- **WHEN** neutral references specify a character and style and the prompt requests a different action or setting
- **THEN** live acceptance SHALL assess the requested action/setting and recognizable reference attributes, rather than treating execution alone as success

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

### Requirement: Prompt sequence generation

The listed still-image profiles SHALL supply a multiline prompt workflow with
one numbered image per nonempty prompt. Flux/Qwen SHALL reuse shared
character/style references. Juggernaut SHALL use shared text instructions.
The node SHALL retain prompt order, support line and blank-line separators and
reject empty input or unsafe filename prefixes without echoing prompt content.

#### Scenario: Several panels

- **WHEN** the user enters three prompts and runs the sequence workflow once
- **THEN** native list mapping SHALL generate three ordered panels with paired numbered filenames and the same shared conditioning

### Requirement: Opt-in high-memory hardware

The component config.json SHALL provide a nominal 96 GB-or-larger hardware
profile with a 95 GiB reported-memory floor, 150 GB disk and a USD 3/hour ceiling.
The ordinary plan and rent targets SHALL consume the selected hardware profile.
The standard option SHALL retain the 32 GiB, 100 GB and USD 1/hour defaults. The
48gb option SHALL require RTX PRO 5000, at least 47 GiB reported VRAM,
100 GB disk and a USD 1/hour ceiling. All host trust requirements
SHALL remain enforced. Preparing this option SHALL NOT deploy it or change the
selected model bundle.

#### Scenario: Prepare the larger option

- **WHEN** the preset and its targets are built or validated
- **THEN** no high-memory rental SHALL be created

### Requirement: Separate application installation

Terraform SHALL own rental creation and exposure. The image SHALL use the configured workspace.
The versioned worker SHALL include the runtime, node sources, locked packages,
profile catalog, workflow files and auxiliary assets. It SHALL download only
the selected weights, enable only the selected nodes and preserve user edits
on restart. No remote application installation SHALL be required.
Traefik SHALL verify Basic credentials for HTTPS and WebSocket requests and
strip the Authorization header. The provider launch command SHALL omit the web login and TLS key.

#### Scenario: Start a fresh worker

- **WHEN** a rental starts with a registered profile
- **THEN** the worker SHALL serve authenticated HTTPS only after the selected nodes load
- **AND** missing required assets or credentials SHALL prevent readiness

#### Scenario: Update a retained installation

- **WHEN** an operator wants to switch the worker release or profile
- **THEN** Terraform SHALL surface replacement in the rental plan so files can be exported first

#### Scenario: Secure the rental endpoint

- **WHEN** the rental has an assigned public IP and mapped SSH port
- **THEN** the controller SHALL deliver a Vault-issued Alwaldend IP certificate and bcrypt login over verified SSH
- **AND** clients SHALL verify the endpoint using the Alwaldend server issuer

### Requirement: Minimal worker runtime

The worker SHALL use the shared Ubuntu base, package its pinned ComfyUI and GPU runtime explicitly and exclude model checkpoints, notebook servers and the CUDA development toolkit.

#### Scenario: Inspect a worker release

- **WHEN** a publisher inspects the Linux AMD64 image
- **THEN** its first layers SHALL match the shared Ubuntu image
- **AND** ComfyUI SHALL load without fetching application packages or starting a rental
- **AND** no layer SHALL contain a bundled model checkpoint, notebook server or the nvcc compiler

#### Scenario: Start a rental

- **WHEN** a caller launches the worker in entrypoint mode
- **THEN** the worker SHALL start its packaged OpenSSH server with the account public key before model downloads
- **AND** the rental request SHALL contain only the profile and port mappings as startup inputs
- **AND** any model credential SHALL travel with certificate delivery over verified SSH

### Requirement: Run ComfyUI with CUDA 13

The worker SHALL provide CUDA 13.0 builds of PyTorch and torchvision and keep the existing profile catalog.

#### Scenario: Load the worker offline

- **WHEN** a worker is inspected without a GPU or a network
- **THEN** PyTorch SHALL report CUDA 13.0 and both torchvision and the ComfyUI backend SHALL load

### Requirement: Worker readiness and renewal

The worker SHALL use one backend port for startup, readiness and forwarding. Certificate delivery and renewal on a retained rental SHALL work without free GPU capacity.

#### Scenario: A paid worker needs a certificate

- **WHEN** the rental already exists and no new offer is available
- **THEN** the operator can deliver or renew TLS without a new allocation

#### Scenario: SSH stops during service

- **WHEN** the worker loses its SSH daemon unexpectedly
- **THEN** the worker SHALL report the daemon failure and exit unsuccessfully

### Requirement: Native Python locks for the GPU worker

The worker SHALL package its Python dependencies from native uv locks for Linux AMD64 and Python 3.12. The build SHALL retain separate CUDA and PyTorch layers and isolate RES4LYF from profiles that omit it.

#### Scenario: Build the pinned worker

- **WHEN** Bazel builds the worker from the checked-in locks
- **THEN** the image contains the selected CUDA 13 runtime and profile dependencies without installing packages at startup

### Requirement: Recoverable worker setup

An allocation SHALL use the offer reviewed in its Terraform plan. Editable workflows and poses SHALL become visible only after a complete write and SHALL preserve existing files.

#### Scenario: Marketplace ordering changes

- **WHEN** another matching offer moves ahead of the approved offer during apply
- **THEN** the rental still requests the approved offer

#### Scenario: Interrupted first copy

- **WHEN** the worker fails while writing a new asset
- **THEN** the next start can install the complete asset without overwriting user edits
