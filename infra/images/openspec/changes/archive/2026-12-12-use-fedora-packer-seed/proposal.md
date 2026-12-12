## Why

Fedora's installer could not reach the Packer controller's Kickstart HTTP
listener on the XCP-ng build network.

## What Changes

Attach Kickstart as local install media and discover the installed guest through
Xen guest tools.

## Capabilities

### New Capabilities

- `fedora-install-media`: Deliver Fedora Kickstart over the Packer seed CD.
