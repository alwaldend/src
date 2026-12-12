## Why

Fedora Cloud and Talos NoCloud are published as shared XCP-ng templates.
Operators need a separate native Packer configuration for each image.

## What Changes

- Give each image its own Packer template and an explicit XCP-ng deploy target.
- Use the Vates XenServer Packer plugin for deployment.

## Capabilities

### New Capabilities

- `xcp-ng-image-deploy`: Deploy the shared images as XCP-ng templates through the Vates plugin.

### Modified Capabilities

None.

## Impact

The Images project owns both Packer configurations and deployment targets.
