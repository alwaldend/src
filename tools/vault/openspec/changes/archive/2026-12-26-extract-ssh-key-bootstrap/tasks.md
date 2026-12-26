## 1. Extract the command

- [x] 1.1 Move the command and documentation into tools/vault with neutral inputs; verify no infrastructure dependencies or service-specific identifiers remain in its implementation.
- [x] 1.2 Update Forgejo packaging and keep its acceptance fixture in infra; verify the actual CLI/Terraform fixture and setup runfiles.
- [x] 1.3 Run owner specification checks, repository quality and semantic lint, review the aggregate candidate and prepare the existing PR update.
- [x] 1.4 Publish validated public key material as a sibling KV entry.

## Archive review

The SSH key helper checks the key pair and fingerprint, limits the sibling
entry to public data and uses create-only cache writes.
