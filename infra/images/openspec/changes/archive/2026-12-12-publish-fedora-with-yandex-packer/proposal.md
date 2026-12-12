## Why

Copying a disk into Object Storage leaves operators without a Compute Cloud
image to launch.

## What Changes

Replace the Fedora Cloud upload script with the pinned Packer Yandex import
post-processor behind the existing deployment command.

## Capabilities

### New Capabilities

- `yandex-image-publication` registers Fedora Cloud in Compute Cloud.

## Impact

Publication requires image creation and temporary storage key permissions.
Terraform uses the Images backend and cloud account. Proxmox keeps its disk input.
