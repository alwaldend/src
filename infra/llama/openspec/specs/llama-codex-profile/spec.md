# llama-codex-profile Specification

## Purpose

Codex verifies the llama rental endpoint against Vault and uses the current
web login to authenticate over HTTPS.

## Requirements

### Requirement: Publish the authenticated rental endpoint

The rental configuration SHALL record the observed HTTPS URL in Vault. Access to the public API SHALL require Basic authentication over TLS.

#### Scenario: Rental address becomes available

- **WHEN** the provider observes the address and Terraform reconciles the rental configuration
- **THEN** the Vault endpoint record contains the current public HTTPS URL

### Requirement: Supply Basic authentication at launch

The llama package SHALL supply Basic authentication to the Codex process
using the current Vault login.

#### Scenario: Launch with the provisioned rental

- **WHEN** the installed profile starts Codex through the llama target
- **THEN** the target verifies the profile endpoint against Vault and supplies the Basic header to Codex through its environment
