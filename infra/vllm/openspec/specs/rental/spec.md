# rental Specification

## Purpose

The vLLM service runs vLLM-Omni on loopback on a verified single-GPU rental
using a dedicated team credential.

## Requirements

### Requirement: Private Omni rental

The component SHALL use an isolated Vault-backed team credential and start
vLLM-Omni on loopback on a verified single-GPU rental.

#### Scenario: Serve a public model

- **WHEN** the configuration selects a pinned upstream CUDA image and a public repository ID
- **THEN** the server starts with Omni enabled and SSH forwarding reaches the API without a public web port

#### Scenario: Reject unsafe inputs

- **WHEN** the image is rolling or the model contains shell syntax
- **THEN** validation rejects the configuration before rental

#### Scenario: Use GGUF diffusion weights

- **WHEN** a public GGUF selector is supplied
- **THEN** startup installs the pinned plugin before serving the base model with the selected transformer and stops on installation failure

#### Scenario: Enable automatic tool selection

- **WHEN** a model-specific tool parser is supplied instead of diffusion weights
- **THEN** the server enables automatic tool choice with that parser

#### Scenario: Select a deployment

- **WHEN** an operator omits one or both profile names
- **THEN** the rental uses the corresponding defaults from the project deployment configuration

#### Scenario: Reject unknown profiles

- **WHEN** either requested profile does not exist
- **THEN** Terraform rejects it before renting compute

#### Scenario: Serve speech

- **WHEN** an operator selects `drama-3`
- **THEN** the rental starts `fishaudio/drama-3` with the native Omni speech pipeline on loopback without installing the GGUF plugin
