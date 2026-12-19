## Context

The backup module couples encrypted versioning to archival storage, grants
and a Vault metadata record. Repository storage needs none of those defaults.

## Decisions

Use a standalone AppRole, the shared folder account and the Vault HTTP backend.
Keep the key and bucket in the same folder and use the Yandex S3 endpoint.

Give readers and global admins separate service accounts with matching
bucket and KMS roles. Restrict each Vault group to its own S3 credential.
Enroll only the development deployment AppRole for the two host mounts. This avoids
automatic access for unrelated AppRoles and requires no prefix policy.

## Risks / Trade-offs

Previous versions consume storage. Protect the KMS key against deletion
because losing it makes those versions unreadable. Rotate the corresponding
shared S3 key when a member leaves, since removing Vault access alone cannot
revoke a downloaded credential.
