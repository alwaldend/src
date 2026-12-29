## Why

Changing the virtual hardware or patch sequence requires editing Go. The
Kubernetes endpoint also assumes the emulator's first DHCP lease.

## What Changes

Load the virtual machine settings and ordered Talos patches at launch.
Use one address for DHCP and the guest API endpoint.

## Capabilities

### Modified Capabilities

- `qemu-boot` will read the launch settings independently of disk assembly.

## Impact

Only the desktop launcher, its runfiles, seed generator, tests and usage
instructions change. The image remains reusable across launches.
