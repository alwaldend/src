## Why

The current Vast build serves the model API, but the authenticated browser URL returns 404.

## What Changes

- Install the matching llama.cpp b13019 release UI on the existing rental with Ansible.
- Serve the UI through the existing authenticated HTTPS endpoint.

## Capabilities

### New Capabilities

- `llama-writing-ui`

### Modified Capabilities

## Impact

The llama Ansible playbook and the documented rental connection steps.
