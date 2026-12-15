## Context

The site folder already has an account managed by the organization root.
The repository publisher uploads a disk, signs a temporary download URL
and waits for Compute to copy it.

## Goals / Non-Goals

Keep storage provisioning independent of the guest build. Build and
publish the disk in one command. Keep deployment and DNS separate.

## Decisions

Use the site's AppRole with a dedicated Vault backend. Share a single
bucket name between Terraform and the publisher. Terraform uses IAM.
Only the publisher needs the folder's existing S3 key for signing.

Configure default encryption on the transfer bucket with a dedicated
Yandex KMS key in the same folder. The existing folder account can
encrypt uploads and sign downloads that require decryption. Keep the
bucket local to this root so staging disks expire without backup versions.

Pass the OPS disk and checksum as runfiles to the publisher. Verify the
SHA-256 before contacting Yandex and include the digest in the object key.
Callers that supply a disk without a checksum keep the existing key format.

## Risks / Trade-offs

Use the website staging limit of 10 GiB and one-day expiration to bound
temporary storage. Use a disk digest in the upload path to avoid replacing
a different disk during import. Keep original disks elsewhere.
