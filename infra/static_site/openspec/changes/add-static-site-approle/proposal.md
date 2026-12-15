## Why

The planned Caddy unikernel needs a dedicated provisioning identity before
the project can manage Yandex Cloud resources.

## What Changes

Add the static site project, its standalone Vault AppRole and shared group registration.
Document IMDSv2 for temporary S3 credentials and require mTLS for the Caddy admin API.

## Capabilities

### New Capabilities

- `site-provisioning` covers the project identity and bootstrap order.

### Modified Capabilities

None.

## Impact

The shared Vault root will look up the new identity. Operators must apply
the standalone root first. This change provisions no hosting resources.
