## Why

T3 Code needs an isolated Codex configuration and a way to discover and authenticate to the current Vast rental.

## What Changes

- Publish the observed HTTPS endpoint to the llama Vault namespace.
- Expose an authenticated Codex launch target for the dev1 profile.

## Capabilities

### New Capabilities

- `llama-codex-profile`: Launch Codex against the authenticated rental API.

## Impact

The llama package owns Vault publication and the runtime launcher. The dev Ansible package owns profile installation.
