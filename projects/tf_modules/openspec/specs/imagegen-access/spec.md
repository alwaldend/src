# imagegen-access Specification

## Purpose

The image generation module provisions GPU rentals with HTTPS access, selected
runtimes and optional authenticated model downloads.

## Requirements

### Requirement: Optional gated model downloads

The base module SHALL accept an optional sensitive Hugging Face
token for its Forge native downloads without placing credentials in model URLs, manifests
or public outputs. Public-download callers SHALL require no token. Access and
license acceptance SHALL remain the caller's responsibility.

#### Scenario: Gated publisher file

- **WHEN** the caller supplies an authorized Vault-sourced token
- **THEN** the Forge native downloader SHALL receive it without changing service exposure

### Requirement: Imagegen access

The module SHALL default to `ssh_only`. In `exposed` mode it SHALL publish
only 7860/tcp for the application through a dedicated Caddy proxy with TLS
and HTTP Basic authentication. The selected runtime, portal, Jupyter and
TensorBoard SHALL stay on loopback. The module SHALL reject unsafe template
options and weak credentials and disable outbound tunnels and synchronization.

#### Scenario: Authorized configuration

- **WHEN** an operator supplies valid reviewed configuration
- **THEN** the declared behavior SHALL be available through repository-owned targets

#### Scenario: Offline validation

- **WHEN** validation runs without live credentials
- **THEN** it SHALL NOT rent capacity or write live secrets

### Requirement: GPU and hosting constraints

The module SHALL require at least 32 GiB VRAM per GPU, request verified datacenter
capacity, and reject offers without returned hosting_type=1 and verification=verified.
It SHALL preserve the configured hourly price ceiling and SHALL NOT fall back to
community hosts or smaller GPUs.

#### Scenario: Missing certified tier metadata

- **WHEN** an offer has insufficient GPU memory or lacks certified tier metadata
- **THEN** Terraform SHALL fail before creating a rental

### Requirement: Approved native runtime

Each native image-generation consumer SHALL declare an explicit image tag and SHALL inherit no template by default. Optional reviewed templates SHALL
contain only environment assignments. The module SHALL preserve loopback-only
management tools and expose only the authenticated image-generation HTTPS proxy when selected.

#### Scenario: Default image-generation rental

- **WHEN** the image-generation root provisions without an optional template
- **THEN** it SHALL use the explicitly configured image tag without stock template ports or provisioning scripts

### Requirement: External model components

The module SHALL support public safetensors text-encoder files and an optional
selection of a declared checkpoint and encoder/VAE modules in native Forge settings.
It SHALL preserve the existing HTTPS authentication and loopback bindings.

#### Scenario: Chroma components

- **WHEN** the caller selects a checkpoint, encoder, and VAE declared in model_downloads
- **THEN** the provisioner SHALL stage them in their Forge directories and startup SHALL select them globally and for the chosen UI preset

### Requirement: Runtime module boundaries

The base module SHALL own offer selection, rental lifecycle, native downloads and
access controls without Forge-specific paths or settings. Separate Forge and
ComfyUI modules SHALL configure their native model directories and loopback
listeners while preserving base constraints and connection outputs. ComfyUI SHALL
retain its bundled API wrapper on loopback and disable unapproved custom nodes and partner APIs.

#### Scenario: ComfyUI access

- **WHEN** an exposed ComfyUI rental is configured
- **THEN** only the authenticated HTTPS proxy and account SSH SHALL be published, with ComfyUI on loopback and model files in native ComfyUI directories

### Requirement: Approved ComfyUI node provisioning

The ComfyUI wrapper SHALL provision the image and secured runtime without
application assets in Terraform startup. The shared comfyui_tools Ansible role
SHALL install approved immutable Git repositories, hash-locked requirements,
first-party node sources and complete selected native workflows/Apps. It SHALL
allowlist only selected installed node directories. The base SHALL preserve
Ansible-managed runtime arguments across reboot and retain the provider-owned
startup transport and 16,384-byte limit.

#### Scenario: Approved style-reference node pack

- **WHEN** a caller supplies a reviewed node repository and requirements to Ansible
- **THEN** the role SHALL fetch the pinned source and install requirements with mandatory hashes and no dependency resolution
- **AND** the rental startup SHALL contain no application installation payload

#### Scenario: Configured workspace

- **WHEN** a caller supplies a valid alternate absolute workspace directory
- **THEN** the native bootstrap SHALL initialize that workspace and the deployment SHALL install assets under its ComfyUI application directory
- **AND** traversal and shell syntax SHALL be rejected

### Requirement: Native checkpoint layout

The shared ComfyUI runtime declaration SHALL default checkpoint paths to models/diffusion_models
and the Ansible deployment SHALL support an explicit models/checkpoints selection for all-in-one SDXL
checkpoints. Other model directories and access controls SHALL remain unchanged.

#### Scenario: All-in-one SDXL checkpoint

- **WHEN** a caller selects models/checkpoints
- **THEN** the Ansible role SHALL stage checkpoint files there for CheckpointLoaderSimple without changing encoder or VAE paths
