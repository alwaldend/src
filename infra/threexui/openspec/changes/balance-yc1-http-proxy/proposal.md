## Why

HTTP proxy clients on yc1 need the same healthy Mullvad relay selection that VLESS clients already have.

## What Changes

- Add a dedicated authenticated HTTP listener on yc1 that routes through the existing Xray Mullvad balancer.

## Capabilities

### Modified Capabilities

- `infra-threexui` gains a load-balanced HTTP proxy.

## Impact

The shared node Terraform module configures the additional inbound and its routing. Secure1 can migrate independently after the listener is available.
