# infrastructure-approle-guidance Specification

## Purpose

Each new infrastructure AppRole has a dedicated Terraform root and state
backend.

## Requirements

### Requirement: Standalone AppRole guidance

The infrastructure skill SHALL require a dedicated Terraform root and backend for each new infrastructure AppRole.

#### Scenario: Add an infrastructure component

- **WHEN** a component needs a new Vault AppRole
- **THEN** the skill directs the author to a standalone Terraform root and explains how the shared stage resolves its identity
