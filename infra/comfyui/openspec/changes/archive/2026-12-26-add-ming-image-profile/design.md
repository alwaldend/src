## Design

Use the existing 48 GB hardware and model selectors. The shared catalog owns
checkpoint pins and workflows. Ansible stages the declared model assets and
saved workflow and App pairs through its ordinary profile installation path.
The deployment's default profile remains operator-selected.

Verify package installation offline. Measure GPU memory and image quality on an
authorized endpoint.

## Verification

The offline Ansible fixture exercises the full installation path with six local
model substitutes, both first-party node packages, and all 18 workflow and App
files. Its `profile-workflows.json` receipt records the Ming profile without a
live operation.
