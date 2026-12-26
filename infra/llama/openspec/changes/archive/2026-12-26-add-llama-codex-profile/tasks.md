## 1. Implementation

- [x] 1.1 Publish the rental endpoint to Vault and grant lifecycle access.
- [x] 1.2 Expose the Vault inputs and the llama Codex launch target.
- [x] 1.3 Verify the Terraform and launch contract offline.

## Archive review

Terraform installs TLS before publishing the endpoint. The Codex launch target
checks the current endpoint and injects Basic authentication via the
environment.
