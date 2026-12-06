## ADDED Requirements

### Requirement: Llama rental

The llama.cpp rental SHALL use dedicated Terraform state and credentials and expose its UI and API through password-protected HTTPS. It SHALL retain SSH forwarding.

#### Scenario: Use the component configuration

- **WHEN** an operator supplies a compatible pinned Vast.ai llama.cpp image and provisions the rental
- **THEN** the shared module selects one verified GPU with at least 47 GiB of VRAM, boots the configured GGUF with a 131072-token default context, and exposes the service through its authenticated HTTPS proxy.

#### Scenario: Store and remove the web login

- **WHEN** the operator provisions the rental
- **THEN** Terraform stores the generated web login with a 64-character random alphanumeric password in the component Vault namespace before creating the rental.
- **AND** Terraform deletes the managed login when it releases the rental.
