## Context

The rental is accessible on dev1 through a loopback SSH forward.

## Goals / Non-Goals

Preserve the shared provider. Diffusion-only models cannot drive Codex.

## Decisions

Use the existing profile role, derive the model and context from the local API and disable built-in image generation.

## Risks / Trade-offs

The operator must keep the tunnel open and reinstall the profile when changing models.
