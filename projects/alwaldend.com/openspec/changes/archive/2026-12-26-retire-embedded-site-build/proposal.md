## Why

The shared static site project now owns the guest. The website can
publish its rendered output without embedding it in a VM image.

## What Changes

Remove the website-specific Go server, OPS inputs and image builders.
Retain existing VM definitions and the Hugo and Pages targets.

## Capabilities

### New Capabilities

- `website-build` defines the boundary between site content and guest builds.

### Modified Capabilities

None.

## Impact

Existing deployments retain their published disks. Terraform now owns
both private addresses and derives the production origin from the zone.
