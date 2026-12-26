## Why

XCP-ng roots repeat VM settings and pin both memory limits to the same value.
A common module can provide a bounded dynamic range while allowing workloads
that need fixed RAM to request it.

## What Changes

Package a template-based VM with compute, disk, network and power defaults.
Test planned arguments offline against the pinned Xen Orchestra provider.

## Capabilities

### New Capabilities

- `xenorchestra-vm` supplies shared VM defaults and memory validation.

## Impact

Adds a reusable Terraform module. Provider authentication, state and deployment
stay with callers.
