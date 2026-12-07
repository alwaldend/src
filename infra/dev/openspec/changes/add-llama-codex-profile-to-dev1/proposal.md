## Why

Dev1 owns the Codex homes used on the development workstation.

## What Changes

Install the opt-in llama Codex home through the dev1 Ansible package, using the
llama component's Vault inputs and Codex launch target.

## Capabilities

### New Capabilities

- `dev1-llama-codex-profile`: Install an isolated Codex home for the Vast rental on dev1.

## Impact

The dev1 package owns the installation and the llama package owns inference
credentials and runtime launch.
