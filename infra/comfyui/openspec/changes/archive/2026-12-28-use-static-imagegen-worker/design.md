## Context

Installing ComfyUI assets over SSH splits the rental across two deployment systems.

## Goals / Non-Goals

Build one pinned OCI worker. Select its model at rental creation, keep authenticated access and remove the playbook. No live changes.

## Decisions

Pin the existing CUDA base by digest. Use direct SSH mode with a compact startup message and the base certificate hook. Keep credentials and profile weights outside added layers.

## Risks / Trade-offs

A profile or image change can replace the paid instance. Export results first. Offline tests cannot establish GPU readiness.

## Verification

The mocked Terraform tests cover the default login, gated Flux and unknown profile rejection. The layer test staged 18 profiles and 259 workflow and App files, checked all 46 pose pairs on the three pose-enabled profiles and preserved edits on restart. The worker tests also exercised authenticated proxying, node readiness and redirected and cached downloads. No rental, certificate issuance or GPU execution was attempted.

Review against 86aea9d4a covered the worker, profile resolution, moved instance address and consumers. The implementation uses one launch template for both callers and drops the remote installation stage. The review tightened credential isolation and backend exit handling. In a long worktree, use a short task-local temporary directory for mocked Terraform provider sockets. That resolved the socket path failure without changing the host.

Use the pinned Traefik binary from the Llama image with the Vast certificate trusted by the ComfyUI CLI. An offline test started Traefik from its OCI layer and verified authenticated HTTPS and WebSocket traffic, denied unauthenticated access and checked header removal. The Terraform test also rejects raw login passwords in the startup request.
