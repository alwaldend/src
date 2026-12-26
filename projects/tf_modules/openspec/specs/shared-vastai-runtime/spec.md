# shared-vastai-runtime Specification

## Purpose

Direct and application rentals use the same Vast.ai offer filters for GPUs,
cost, storage, transfer and host verification.

## Requirements

### Requirement: Share Vast.ai offer selection

The offer module SHALL apply the same GPU, pricing, storage, transfer and verification constraints to direct rentals and shared application rentals.

#### Scenario: Select a rental

- **WHEN** a caller supplies its hardware requirements and direct port count
- **THEN** the module returns an eligible offer ID and leaves instance creation to the caller

#### Scenario: No eligible offer

- **WHEN** the marketplace returns no offers or an offer outside the required tier, price or GPU bounds
- **THEN** selection fails before a rental request
