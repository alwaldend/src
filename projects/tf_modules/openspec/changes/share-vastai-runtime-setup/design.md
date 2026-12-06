## Context

ComfyUI and llama.cpp need the same rental, access and offer policies. Move the existing base to `vastai_instance` and support model selection through a constrained native environment setting.

## Decisions

Keep runtime-specific behavior in adapters. Preserve the existing ComfyUI configuration and deployment lifecycle. Validate with offline fixtures.
