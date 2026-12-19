## Why

Agents need guidance on how to include upstream artifacts that can be fetched reproducibly.

## What Changes

Teach the dependency skill to prefer pinned Bazel downloads over Git LFS for upstream artifacts and cover the choice in its evaluation configuration.

Extend project layout guidance to distinguish durable repository artifacts from intermediate results. Keep upstream downloads pinned.
