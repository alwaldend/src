## Why

Android applications and the WebRTC viewer need outbound connections for
ordinary development. The initial isolated launcher only provides loopback.

## What Changes

- Give the session outbound connectivity by default using host `pasta`.
- Retain an explicit `--offline` option without host port forwarding.

## Capabilities

### Modified Capabilities

- `cuttlefish-host` gains network selection for development launches.

## Impact

Session networking stays local to the launcher. Android sources, system
services and persistent host network settings stay unchanged.
