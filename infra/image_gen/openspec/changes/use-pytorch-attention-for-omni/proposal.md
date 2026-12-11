## Why

The managed image's xFormers build cannot run Omni's masked attention on the RTX PRO 5000 Blackwell.

## What Changes

- Select native PyTorch cross-attention when installing the Omni profile.

## Capabilities

### New Capabilities

- `omni-runtime-attention` supports Omni generation on the managed Blackwell rental.

## Impact

The image-generation playbook reconciles the service arguments on the selected rental.
