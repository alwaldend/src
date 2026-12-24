## Why

GPU workers need SSH without installing packages at startup.

## What Changes

Ubuntu image builds SHALL provide pinned OpenSSH packages for opt-in consumers.

## Capabilities

### New Capabilities

- `ubuntu-ssh` covers custom worker startup.

## Impact

Changes infra/images for Vast.ai rentals. No deployment.
