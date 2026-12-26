## Context

The upstream CUDA container lacks the Vast-native service stack.

## Goals / Non-Goals

Support one public model per rental. Public ingress and gated downloads are out of scope.

## Decisions

Keep marketplace checks and forwarding in the shared module. Allow a direct
startup command only for SSH rentals. Keep the image pin, plugin version, model options and hardware limits in
`deployment.json`. Expose only model and hardware profile names to operators. Only GGUF rentals install a pinned binary plugin at startup.
Pass the diffusion configuration as a single JSON argument. Generative
models can instead select a tool parser for Codex.

## Risks / Trade-offs

The caller must check model memory and driver compatibility. Boot and inference
need a separately authorized paid test.
