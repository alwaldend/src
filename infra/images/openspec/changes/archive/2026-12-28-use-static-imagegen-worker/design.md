## Context

The image generation worker needs access to both existing publishers.

## Goals / Non-Goals

Allow the worker package to use the common build-derived inventory and registry configurations. No live changes.

## Decisions

Grant the same narrow package visibility as the other workers.

## Risks / Trade-offs

Building an inventory does not publish an image.

## Verification

Built the worker, both registry publishers and the load target locally. The publication test matched both release tags to the built Linux AMD64 OCI manifest. No registry writes were made.
