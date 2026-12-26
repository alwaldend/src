## 1. Profile installation

- [x] 1.1 Register the pinned H3 weights and verify the package exposes the
      four files at the paths used by the ComfyUI loaders.
- [x] 1.2 Document model selection, the saved workflows, and rental sizing.
      Validate the OpenSpec change and run the offline Ansible checks.
- [x] 1.3 Register both generated workflows and verify that the packaged
      Ansible playbook installs them.
- [x] 1.4 Update the bundle guide and disk estimate for the
      [Reference-to-Video workflow](../../../../../../projects/comfyui_tools/openspec/changes/archive/2026-12-26-add-minimax-h3-reference-to-video/design.md).

## 2. Deployment

- [x] 2.1 Select MiniMax H3 Video on the 48 GB hardware profile and validate
      the deployment package.
- [x] 2.2 Provision the rental, install the profile, and verify the installed
      models and workflows through the running service.

## 3. Control-room video deployment

- [x] 3.1 Allow invocation-time hardware and model selection and validate
      the deployment package.
- [x] 3.2 Provision the rental with the hardware override, verify the
      selected bundle, and submit a first/last-frame workflow to the service.

## Archive review

The H3 catalog lists seven video workflows. The November 23 deployment notes
record verified files on 48 GB hardware and a submitted job.
