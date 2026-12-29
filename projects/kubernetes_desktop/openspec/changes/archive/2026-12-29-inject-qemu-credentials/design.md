## Context

Talos reads embedded documents before NoCloud user data. The complete
platform configuration replaces the early settings.

## Goals / Non-Goals

Reuse one base disk across disposable guests. Installation and Kubernetes
bootstrap remain separate work.

## Decisions

Embed the public device rules and hostname. Apply that same file and the
scheduling patch when generating a fresh control plane at launch. Attach
a read-only CIDATA seed after the writable VirtIO disk.

## Risks / Trade-offs

The base disk alone lacks an identity. A private temporary directory limits
the lifetime of the seed and guest writes.
