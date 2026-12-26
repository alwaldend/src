## 1. Repository management

- [x] 1.1 Cover repository creation, visibility, metadata and invalid names offline.
- [x] 1.2 Package repository management and scoped Vault authentication.
- [x] 1.3 Document operator steps and verify offline checks.
- [x] 1.4 Restrict writer group access to the image upload credential and verify the planned policy.
- [x] 1.5 Load repository settings from a checked-in Docker config and reject invalid entries.
- [x] 1.6 Grant the Images entity membership in Docker writers.
- [x] 1.7 Declare the public `infra_llama` image repository.

## Archive review

Docker Hub resources enforce config keys, public defaults and deletion guards.
The writer-only policy group contains just the Images identity.
