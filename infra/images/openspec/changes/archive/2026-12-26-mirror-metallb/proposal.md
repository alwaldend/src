## Why

MetalLB speakers and the controller must pull their images from Forgejo at
installation.

## What Changes

Add their multi-platform digests to the Images publication workflow. Check
the inventory against the Helm chart.

## Capabilities

The existing OCI publication contract covers this additional inventory.

## Impact

Building the publisher is offline. Publishing to Forgejo is a separate operation.
