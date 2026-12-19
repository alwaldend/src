## Context

The backup module couples encrypted versioning to archival storage, grants
and a Vault metadata record. Repository storage needs none of those defaults.

## Decisions

Use a standalone AppRole, the shared folder account and the Vault HTTP backend.
Keep the key and bucket in the same folder and use the Yandex S3 endpoint.

Give readers and global admins separate service accounts with matching
bucket and KMS roles. Restrict each Vault group to its own S3 credential.
Enroll only the development deployment AppRole for the two host mounts. This avoids
automatic access for unrelated AppRoles while project writers use explicit prefix policies.

## Risks / Trade-offs

Suspend native versioning and require conditional creation for all writers. Protect the KMS key against deletion
because losing it makes existing objects unreadable. Rotate the corresponding
shared S3 key when a member leaves, since removing Vault access alone cannot
revoke a downloaded credential.

## Rollout

The repository bucket state moved the policy from the conditional index
to `yandex_storage_bucket_policy.writers` in place. It now applies even
without project members. The live policy requires conditional uploads.
Versioning was suspended in place. All 79 replacement keys were verified
before their predecessors were removed by version ID. The final inventory
contained no noncurrent versions or deletion markers.
