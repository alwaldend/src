## Context

Extract model validation, directory setup and file installation from the ComfyUI role. Support both Safetensors and GGUF with caller-owned service notifications.

## Decisions

Keep runtime-specific behavior in adapters. Preserve the existing ComfyUI configuration and deployment lifecycle. Validate with offline fixtures.
