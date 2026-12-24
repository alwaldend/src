# rental-access Specification

## Purpose

Make direct SSH available without runtime package downloads on Llama rentals.

## Requirements

### Requirement: Custom worker startup

The worker SHALL start image-provided SSH before model downloads in Entrypoint mode.

#### Scenario: Entrypoint rental

- **WHEN** Vast.ai supplies the registered account key through `SSH_PUBLIC_KEY`
- **THEN** SSH and HTTPS use explicit direct mappings and the worker authorizes the account key without a Terraform key input or startup package installation
