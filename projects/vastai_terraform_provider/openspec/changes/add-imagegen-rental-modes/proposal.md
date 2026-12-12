## Why

Terraform's mock provider returns an empty list for the nested offer fixture.
The loopback API can inspect actual requests from the ComfyUI wrapper.

## What Changes

- Check offer ordering and contract stability through the existing Terraform CLI suite.

## Capabilities

The shared Terraform module owns the behavior. Provider behavior is unchanged.

## Impact

Only the offline acceptance fixture changes.
