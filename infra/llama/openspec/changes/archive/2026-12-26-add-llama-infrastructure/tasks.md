## 1. Implementation

- [x] 1.1 Add the component configuration and documentation.
- [x] 1.2 Verify the affected offline workflows.
- [x] 1.3 Enable the shared authenticated HTTPS proxy and verify the Vault login lifecycle offline.
- [x] 1.4 Replace the rental Ansible stage with a profile-aware image and Terraform startup settings.

## Rental TLS

- [x] Issue an IP certificate and install it through verified SSH before publishing the endpoint.
- [x] Delegate HTTPS to Traefik and downloads to llama.cpp.
- [x] Use the same executable for the OCI entrypoint and Vast SSH startup.
- [x] Own the image, entrypoint and release metadata under `infra/llama/image`.
- [x] Keep model settings in profiles and render Traefik routes from a template.
- [x] Deliver one complete configuration over OpenSSH with atomic rotation.
- [x] Select an offer through the shared policy and manage the Llama instance directly.
- [x] Select `infra_llama` and reject the retired repository for image overrides.
- [x] Allow the deployment identity to read only the configured PKI mount metadata for Terraform certificate refresh.
- [x] Show the direct Vast.ai rental, image startup and verified TLS delivery in the architecture diagram.

## Archive review

The Ubuntu worker and Terraform root provide direct SSH, a Vault login before
rental, PKI refresh, TLS installation and an authenticated endpoint.
