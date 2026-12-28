# vastai-offer-order Specification

## Purpose

Declare both sort orders alongside the shared Vast.ai filters and apply the requested order before limiting results.

## Requirements

### Requirement: Mode-specific Vast.ai searches

The module SHALL submit the selected price priority while preserving hardware constraints, transfer caps, offer pins and the existing contract lifecycle.

#### Scenario: Short session

- **WHEN** ComfyUI uses its default mode
- **THEN** the search requests download price, then hourly price, then descending download speed

#### Scenario: Long session

- **WHEN** the mode is `long-running`
- **THEN** the search requests hourly price, then download price, then descending download speed

#### Scenario: Invalid selection

- **WHEN** the caller supplies an unknown mode
- **THEN** Terraform rejects the input before rental

### Requirement: Select CUDA 13 hosts by default

The default Vast.ai offer query SHALL require a reported CUDA capability of at least 13.0 while retaining the existing hardware, pricing and verification constraints.

#### Scenario: Select a default host

- **WHEN** a consumer requests a GPU with the shared defaults
- **THEN** the submitted search SHALL require cuda_max_good of at least 13.0

### Requirement: Plan-time offer selection

The module SHALL expose the first eligible offer ID during planning. By default an empty search SHALL fail. Callers handling existing contracts MAY opt into a null ID for an empty search.

#### Scenario: Retained rental without spare capacity

- **WHEN** a caller opts into empty results and no offers are available
- **THEN** the module returns a null ID, allowing the instance to retain its existing offer
