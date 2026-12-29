## Context

Replicated GPU code compresses poorly in the existing gzip layers.

## Goals / Non-Goals

Compress worker layers by default. Leave active rentals alone.

## Decisions

Use the compressor already pinned for OCI builds with a long matching window. Keep previously published release definitions stable.

## Risks / Trade-offs

The new worker requires a CUDA 13 host and a container engine that accepts Zstandard layers. Verify descriptor types, base layer identity and a local OCI startup.

## Verification

The nine worker file layers in the ComfyUI release all carry the Zstandard media type. Recomputing each compressed digest and each uncompressed layer digest matched the OCI layout. The shared Ubuntu layer retained its digest. Offline Podman startup passed.
