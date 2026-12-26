## Why

The planned Go unikernel needs a dedicated provisioning identity before
the project can manage Yandex Cloud resources.

## What Changes

Add the static site project, its standalone Vault AppRole and shared group registration.
Document the service account's short-lived IAM tokens for S3 requests.

## Capabilities

### New Capabilities

- `site-provisioning` covers the project identity and bootstrap order.

### Modified Capabilities

None.

## Impact

The shared Vault root will look up the new identity. Operators must apply
the standalone root first. This change provisions no hosting resources.
