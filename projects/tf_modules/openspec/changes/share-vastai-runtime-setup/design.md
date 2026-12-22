## Context

ComfyUI, vLLM and llama.cpp share marketplace constraints. The application module and the direct llama.cpp rental each own their launch settings.

## Decisions

Keep runtime-specific behavior in adapters. Preserve the existing ComfyUI configuration and deployment lifecycle. Validate with offline fixtures.
