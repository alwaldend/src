## Why

Container logs currently compete for space with other data under /var.
Limit the impact of a burst of logs and isolate the busiest data for
each node role when provisioning new Talos guests.

## What Changes

Give each node its own log disk, keep kubelet on the ephemeral filesystem
and dedicate a disk to etcd on control planes or containerd on workers.
Reuse the shared Xen Orchestra VM module introduced on the base branch.

## Capabilities

### Modified Capabilities

- `project-tf-modules` will provision separate log and role-specific volumes.

## Impact

The layout is chosen at first boot. The module has no deployed consumers.
The change does not provision guests or migrate existing data.
