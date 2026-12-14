## Why

Operators need an isolated Vast.ai rental for vLLM-Omni with a repeatable release procedure.

## What Changes

Add a Terraform rental and SSH forwarding using the existing vLLM AppRole and team credential.
Select named model and hardware profiles with checked-in defaults.
Support optional GGUF transformer weights or automatic tool calling.

## Capabilities

### New Capabilities

- `rental` provides a single GPU running the upstream Omni server.

## Impact

The shared rental module gains an SSH-only startup option. The project
configuration supplies the rental credential and state backend.
