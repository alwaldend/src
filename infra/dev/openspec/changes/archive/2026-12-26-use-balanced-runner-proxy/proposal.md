## Why

Secure1 jobs currently depend on a single Mullvad relay for external downloads.

## What Changes

- Point the Secure1 runner's TLS forwarder at the dedicated load-balanced HTTP proxy on yc1.

## Capabilities

### New Capabilities

- `balanced-runner-proxy` defines the runner's use of the load-balanced endpoint.

## Impact

Secure1 Ansible deployment requires the yc1 listener to be available.
