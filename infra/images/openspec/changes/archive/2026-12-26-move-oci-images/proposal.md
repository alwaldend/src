## Why

The four upstream packages mixed OCI image pins and chart archives.

## What Changes

Keep each OCI inventory and publication target in its Images definition.
Use the shared OCI publication rule and keep the chart transfer independent.

## Capabilities

### New Capabilities

- `oci-image-publication` — Keep each OCI inventory and publication target in its Images definition.

## Impact

Publication requires the Images Forgejo package grant. Validate offline
without publishing or provisioning access.
