# llama-rental Specification

## Purpose

The llama.cpp rental uses dedicated state and credentials to provide an
authenticated HTTPS interface and SSH forwarding.

## Requirements

### Requirement: Llama rental

The llama.cpp rental SHALL use dedicated Terraform state and credentials and expose its UI and API through password-protected HTTPS. It SHALL retain SSH forwarding.

#### Scenario: Use the component configuration

- **WHEN** an operator provisions a rental with the Ubuntu worker
- **THEN** the offer module selects one verified GPU with at least 47 GiB of VRAM. The rental root creates the instance directly, boots the configured GGUF with 262144 tokens per slot by default, and exposes the service through its authenticated HTTPS proxy.

#### Scenario: Store and remove the web login

- **WHEN** the operator provisions the rental
- **THEN** Terraform stores the generated web login with a 64-character random alphanumeric password in the component Vault namespace before creating the rental.
- **AND** Terraform deletes the managed login when it releases the rental.

#### Scenario: Install a rental IP certificate

- **WHEN** the rental reports its IP and connection details
- **THEN** Terraform obtains a Vault certificate for that IP and installs it through verified SSH before publishing the endpoint

#### Scenario: Refresh the issued certificate

- **WHEN** Terraform refreshes a running rental
- **THEN** the deployment policy permits reading the configured PKI mount metadata without granting mount administration or extending web reader access
