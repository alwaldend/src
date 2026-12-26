## Why

The shared host port chart needs the Traefik archive at package time.

## What Changes

Expose the existing mirrored chart as a verified Bazel input.

## Capabilities

### Modified Capabilities

- `third-party-flux-mirror` supplies the chart from the existing inventory.

## Impact

The upstream version, digest and publication workflow remain unchanged.
