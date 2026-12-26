# oci-publication Specification

## Purpose

The artifact mirror selects an OCI manifest by its pinned digest and preserves
the release tag at the destination.

## Requirements

### Requirement: Select the pinned manifest

For a supplied OCI layout the mirror SHALL resolve and copy the inventory digest and retain the release tag at the destination.

#### Scenario: Missing pin

- **WHEN** the local layout lacks the pinned manifest
- **THEN** publication fails before registry login

#### Scenario: Docker Hub destination

- **WHEN** an operator selects Docker Hub for a local layout
- **THEN** the mirror authenticates to docker.io and verifies the published tag against the inventory digest

#### Scenario: Multiple registry tags

- **WHEN** a local layout lists tags for Docker Hub and Forgejo
- **THEN** each publisher copies and verifies only its own tags using the same pinned digest
