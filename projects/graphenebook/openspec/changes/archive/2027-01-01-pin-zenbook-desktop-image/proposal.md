## Why

Rebuilding the experimental Zenbook USB image takes hours and requires both
GrapheneOS source trees. The repository bucket already holds the tested disk.

## What Changes

Pin the portable image by digest and expose it through a manual Bazel target.

## Capabilities

### Modified Capabilities

- `android-image` covers retrieving a prebuilt Zenbook desktop disk.

## Impact

A cold download needs bucket read access. The source build stays independent.
