## Why

The guest takes minutes to start under emulation and has no Settings or browser.
A browser should open on demand and close without Kubernetes starting it again.

## What Changes

- Default to KVM while retaining the software profile.
- Include GNOME Settings and discover launchable applications from labeled Kubernetes templates.
- Build Firefox independently and open it on demand on the local Wayland display.
- Keep one Firefox profile on the disposable VM disk across browser and pod restarts.

## Capabilities

### New Capabilities

- `desktop-apps` covers application discovery, launch and native desktop integration.

### Modified Capabilities

- `qemu-boot` defaults to hardware acceleration.

## Impact

The QEMU host needs KVM by default. Local images include Ubuntu's GNOME
Control Center and Mozilla's Firefox. The trusted desktop can launch Jobs
in its namespace. Application pods share the compositor socket.
