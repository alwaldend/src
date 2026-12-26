## Why

Terraform refresh reported the Local Inference GPU VM missing. Retire the instance declaration so the provisioning root stops proposing its recreation.

## What Changes

- Remove the instance declaration and VM address output.
- Remove any remaining instance state binding without a provider destroy operation.
- Keep the separately managed disk, key, networking, and DNS resources.

## Capabilities

### New Capabilities

- `local-inference-vm-retirement` defines how the provisioning root retires the missing instance.

## Impact

The provisioning root stops supplying a host address. Ansible accepts the address of an independently provisioned host.
