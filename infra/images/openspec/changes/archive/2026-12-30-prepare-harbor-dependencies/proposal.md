## Why

The Harbor chart needs images on Forgejo before activation.

## What Changes

Add an OCI inventory and publisher for the components enabled by the pinned Harbor chart.

## Capabilities

### Modified Capabilities

- `oci-image-publication` covers the Harbor registry mirrors.

## Impact

The publisher is available independently. This change performs no transfers.
