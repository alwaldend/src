## Why

Android finishes booting on the Zenbook, but UI processes keep restarting.
Their buffer mapper cannot open the VKMS display device from an app process.

## What Changes

- Expose a DRM render node for software rendering in the ARM64 desktop kernel.
- Check for the render node during the desktop boot test and investigate
  application stability separately from framework startup.

## Capabilities

### Modified Capabilities

- `android-image` gains a render device for ARM64 desktop clients.

## Impact

The Zenbook kernel patch, USB test and documentation change. Reuse the
pinned Android images and retain enforcing SELinux and app protections.
Physical panel output is a separate hardware project.
