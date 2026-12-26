## Why

A single image-generation rental should support comparing MOSS checkpoints with identical storyboard inputs.

## What Changes

- Install the shared edit and pose adapters, checkpoints and OpenPose collection with the Heal profile.
- Exercise the packaged workflow on a temporary rental and inspect its output.

## Capabilities

### New Capabilities

- `moss-storyboard-installation` supplies the model selection and workflows for a storyboard trial.

## Impact

Image-generation profile installation and deployment verification use the existing Terraform and Ansible entry points.
