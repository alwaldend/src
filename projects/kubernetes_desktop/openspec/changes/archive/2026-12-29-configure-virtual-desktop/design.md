## Context

The cached image boots a single disposable node on QEMU user networking.

## Goals / Non-Goals

Keep the existing defaults and host flags. Leave cluster bootstrap and
persistent guests outside this change.

## Decisions

QEMU owns the first IPv4 lease and passes that address to the seed
generator. Talos owns the Kubernetes API port and ordered patch list.
Bazel stages local YAML files separately from the image. Go retains device
ordering, private seed handling and cleanup.

## Risks / Trade-offs

Require explicit isolation and validate machine inputs before launch.
Reject patch paths outside the Talos package. Host acceleration support
and available device models depend on the local QEMU installation.
