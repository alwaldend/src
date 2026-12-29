## Context

The cached disk is reusable. The prototype needs a single configured
QEMU boot with fresh credentials and no installer.

## Goals / Non-Goals

Separate the disk from all per-guest settings. Preserve isolated networking,
private files and cleanup. Kubernetes bootstrap is out of scope.

## Decisions

Use the standard NoCloud profile. Keep the cluster, install and network
settings in `talos/config.yaml`. Let `internal/talos` use the pinned client
to apply the desktop documents and scheduling patch to a fresh control
plane once. QEMU attaches the seed and owns the temporary directory.

## Risks / Trade-offs

The disk alone has no desktop settings. Verify the complete seed and
require a NoCloud-only configuration source in the guest boot test.
