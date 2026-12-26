# shared-vastai-runtime Specification

## Purpose

Vast.ai deployments share model file validation and installation while callers
retain control of credentials and service restarts.

## Requirements

### Requirement: Share model file installation across Vast.ai runtimes

The model file role SHALL validate source, destination and format before installation and preserve ComfyUI authentication and restart behavior.

#### Scenario: Use the shared implementation

- **WHEN** a caller uses the shared setup
- **THEN** A caller can install an immutable GGUF or Safetensors file, with an optional checksum and scoped Hugging Face authorization. The ComfyUI role continues to notify its existing restart handler.
