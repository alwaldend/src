## Context

The project owns the disk definition. The pinned Talos tools support
NoCloud configuration and control plane patches.

## Goals / Non-Goals

Configure one guest with desktop device tags and allow scheduling on that
node. Cluster bootstrap and GNOME remain separate steps.

## Decisions

Use the NoCloud disk profile. Run the pinned talosctl at launch inside the
private guest directory so credentials never enter the image or build
cache. Expose a dedicated seed directory as a read-only FAT volume labeled
CIDATA. Keep the system disk writable and separate from the seed.

## Risks / Trade-offs

The restricted guest cannot pull Kubernetes images. Verify configuration
acquisition and the Talos API independently of Kubernetes readiness.
