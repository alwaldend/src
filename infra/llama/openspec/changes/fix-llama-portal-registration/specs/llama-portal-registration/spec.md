## ADDED Requirements

### Requirement: Llama portal registration

The llama rental SHALL register its primary portal entry as Llama.cpp so the image supervisor starts the inference service.

#### Scenario: Register the native runtime

- **WHEN** Terraform renders the provider startup script
- **THEN** the primary portal entry uses the runtime display name and its existing port.
