## Why

The builder has a dynamic address and a freshly generated SSH host key.
The existing runner commands connect to different machines.

## What Changes

- Add a dedicated SSH command for the rental with strict host key checks.
- Install the missing host build tools and QEMU runtime libraries on the rental through Ansible.
- Install the SDK and NDK on the VM using the existing Android installer and package list.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `preemptible-build-vm` gains authenticated operator access and build prerequisites.

## Impact

Reuse the dev SSH signer. Only the rental receives packages. Role and network settings are unchanged.
