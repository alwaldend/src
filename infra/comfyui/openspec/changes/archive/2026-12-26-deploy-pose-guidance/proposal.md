## Why

Operators need to be able to select a pose when they open an installed
pose-guided workflow.

## What Changes

- Package the repository's existing OpenPoses collection for the installation.
- Stage pose references, graphs, Apps and the corresponding dependencies
  with the Anima and MOSS-Image SFT profiles.

## Capabilities

### New Capabilities

- `pose-guidance-deployment` installs the inputs and dependencies for pose guidance.

## Impact

Image-generation Ansible packaging and profile selection.
