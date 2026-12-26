## Why

The project already pins the upstream disks. Importing Fedora into Compute
requires a private download link but no guest customization.

## What Changes

Remove the Fedora and Talos installers and publish Fedora directly through
the Fedora definition. Keep setup in yc/ and remove the obsolete Proxmox
transfer. Preserve all four upstream definitions. Provide executable
publication rules for prepared disks and pinned OCI inventories. The OCI
inventory migration is a separate change.

## Capabilities

### New Capabilities

- `yandex-image-publication` — Publish the pinned Fedora Cloud base disk directly to Yandex Cloud.

## Impact

Keep prepared XCP-ng imports, storage, state and credentials intact.
This change does not authorize publication or infrastructure changes.
