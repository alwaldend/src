## Why

The repository needs private object storage with immutable object keys and
encryption at rest.

## What Changes

- Add a dedicated Vault AppRole and Yandex Object Storage Terraform root.
- Protect new objects with a dedicated KMS key and reject overwrites.
- Allow direct S3 reads through an opt-in Vault group.
- Let Vault global administrators read and write all object paths.
- Enroll the development deployment identity for read-only host mounts.
- Scope project upload credentials to their individual prefixes.

## Capabilities

### New Capabilities

- `repo-bucket` covers storage and access for repository objects.

## Impact

The component depends on the organization folder and the existing Vault
backend. Clients use the Yandex endpoint directly. The repository bucket supplies the shared asset mount.
