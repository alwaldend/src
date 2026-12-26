# llama-writing-ui Specification

## Purpose

The llama rental serves the writing interface through the same authenticated
HTTPS endpoint as the inference service.

## Requirements

### Requirement: Authenticated llama writing UI

The rental SHALL serve the writing UI bundled with the pinned llama.cpp
release through its authenticated HTTPS endpoint.

#### Scenario: Open the writing UI

- **WHEN** a user authenticates at the root URL of the rental
- **THEN** the running llama service serves the matching UI from the worker image
- **AND** the same authenticated endpoint serves the model API under `/v1`
