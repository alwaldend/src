## Why

The Flux cert-manager test needs the existing OCI digests to check all runtime images.

## What Changes

Expose the inventory to the platform sync tests.

## Impact

No new image or publication behavior. Verify the existing pins against the rendered installation.
