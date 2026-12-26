# vast-portal-service-name Specification

## Purpose

Vast.ai portal entries can display a caller-selected service name while
retaining the service identifier as the default.

## Requirements

### Requirement: Vast portal service name

The shared rental module SHALL support an explicit display name for its primary portal entry and use the service identifier when no name is supplied.

#### Scenario: Register the native runtime

- **WHEN** Terraform renders the provider startup script
- **THEN** the primary portal entry uses the runtime display name and its existing port.
