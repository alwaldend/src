# instance-launch Specification

## Purpose

Preserve custom image entrypoints throughout the Vast.ai instance lifecycle.

## Requirements

### Requirement: Custom worker startup

The provider SHALL support the args launch mode for creation, refresh and import.

#### Scenario: Entrypoint rental

- **WHEN** Vast returns args
- **THEN** the instance retains Entrypoint mode without replacement
