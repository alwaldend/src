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
