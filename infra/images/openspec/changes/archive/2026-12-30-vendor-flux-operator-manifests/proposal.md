## Why

The Images inventory points to an older Flux Operator release than the new local Kustomize base.

## What Changes

Match the existing Flux Operator mirror to the upstream image in the installation manifest. Pin the complete OCI index.

## Impact

Only the Flux Operator inventory changes. The existing Images publisher and registry permissions stay the same.
