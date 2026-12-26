# vllm-profile Specification

## Purpose

The isolated vLLM profile connects Codex to the selected model through a local
SSH tunnel.

## Requirements

### Requirement: Isolated vLLM provider

The profile SHALL use a dedicated home and route Responses requests over the local SSH tunnel.

#### Scenario: Install from a forwarded model

- **WHEN** exactly one model with a usable context window is available
- **THEN** the profile selects that model without changing the shared default
