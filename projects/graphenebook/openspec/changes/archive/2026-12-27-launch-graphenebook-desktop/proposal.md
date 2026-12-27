## Why

Developers have bootable GrapheneBook images but need manual host setup,
graphics selection and guest provisioning to reach the desktop.

## What Changes

- Add a manual Linux x86-64 development launch target.
- Reuse the pinned Cuttlefish package and existing Android build outputs.
- Configure a fresh offline guest and remove it when the session ends.

## Capabilities

### Modified Capabilities

- `cuttlefish-host` gains a disposable desktop session.

## Impact

The launcher needs KVM, unprivileged user namespaces and Bubblewrap.
The Android source lock and images stay unchanged.
