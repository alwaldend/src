## Why

The repository needs private object storage with recoverable versions and
encryption at rest.

## What Changes

- Add a dedicated Vault AppRole and Yandex Object Storage Terraform root.
- Protect new objects with a dedicated KMS key and retain prior versions.
- Allow direct S3 reads through an opt-in Vault group.
- Let Vault global administrators read and write all object paths.
- Enroll the development deployment identity for read-only host mounts.

## Capabilities

### New Capabilities

- `repo-bucket` covers storage and access for repository objects.

## Impact

The component depends on the organization folder and the existing Vault
backend. Clients use the Yandex endpoint directly. No deployment is included.
