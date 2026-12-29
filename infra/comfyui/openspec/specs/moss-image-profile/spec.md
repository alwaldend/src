# moss-image-profile Specification

## Purpose

Provide reproducible public MOSS-Image downloads and matching examples for the
operator's ComfyUI rental without changing its access or spending controls.

## Requirements

### Requirement: MOSS bundle and examples

The configuration SHALL provide a selectable `moss-image` profile with immutable
publisher URLs for both SFT and Base models, a compatible local text encoder,
VAE, edit adapter and color/depth adapter, and matching text, layout, edit and control examples.

#### Scenario: Provision the requested profile

- **WHEN** the operator deploys the selected profile
- **THEN** the worker downloads its models to their matching directories and stages
  the catalog under the ComfyUI user's workflows

### Requirement: Sequence example catalog

The MOSS catalog SHALL include prompt sequences for SFT and Base generation,
SFT and Base layout, editing and color/depth control. The worker SHALL install
these examples alongside the individual workflows at startup.

#### Scenario: Start the MOSS profile

- **WHEN** the operator selects the profile at creation
- **THEN** ComfyUI lists the individual and sequence examples on the rental

#### Scenario: Extend the running instance's examples

- **WHEN** an operator saves additional compatible workflows through the authenticated API
- **THEN** the worker SHALL preserve those entries on restart

### Requirement: Retain 48 GB rental controls

The 48 GB option SHALL retain the existing `48gb` requirements, authenticated
HTTPS, Vault-managed credentials and USD 1/hour ceiling.

#### Scenario: Deploy the MOSS rental

- **WHEN** the operator creates a rental with the `48gb` profile
- **THEN** it requests the existing named 48 GB GPU profile and preserves its
  storage, price and security constraints

### Requirement: Install the Euler Base variant

The MOSS profile SHALL include the Euler Base variant in its image catalog.

#### Scenario: Install the MOSS workflows

- **WHEN** the worker installs workflows for the MOSS profile
- **THEN** the Euler Base variant is installed alongside the existing examples

### Requirement: Install the two-reference edit workflow

The MOSS profile SHALL include the two-reference edit workflow in its image
catalog.

#### Scenario: Deploy the MOSS workflows

- **WHEN** the worker installs the MOSS workflow catalog
- **THEN** the two-reference and single-image edit workflows are both available
