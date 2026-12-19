## Decisions

Use the existing Vault reader and an rclone alias rooted at its bucket.
The pinned client comes from Bazel.

## Risks / Trade-offs

The trusted CI worker and workstation user can copy the shared key.
Revoke and rotate it in the bucket owner and reconcile both hosts.
Provision the reader before relying on cold builds of the migrated pins.

## Verification

The packaged offline inventory test checks both build accounts and the
reader alias with synthetic keys. The deployment package builds without
Vault access.

## Deployment

On 2026-12-19 the tagged Ansible play installed the reader for both build
accounts with mode 0400. The one-time migration removed the old services and
mounts. Both mount tables were clear and both units were absent and inactive.
A repeat run changed nothing. The deployment now manages only the reader.

A cold Bazel fetch on dev1 and a signed S3 read as the secure1 runner
verified the same 494,146-byte Blender scene against its SHA-256 pin.
