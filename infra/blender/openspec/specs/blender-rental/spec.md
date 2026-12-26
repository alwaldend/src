# blender-rental Specification

## Purpose

Run headless Blender renders over SSH on a single Vast.ai GPU.

## Requirements

### Requirement: Rent a Blender worker

The rental SHALL use the published Docker Hub Blender image and the shared offer constraints with at least 32 GiB of VRAM and one direct SSH port.

#### Scenario: Rental receives a port assignment

- **WHEN** Vast.ai assigns the public address and SSH mapping
- **THEN** Terraform exposes the instance ID and direct SSH coordinates without starting an application server

### Requirement: Isolate rental access

The deployment SHALL use a dedicated Vault identity, team key and Terraform state.

#### Scenario: Deliver the team key

- **WHEN** the team root reconciles Blender membership
- **THEN** the generated key goes into the Blender Vault namespace and stays off the GPU host
