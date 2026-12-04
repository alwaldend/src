## Why

Run a dedicated Nanos website VM on XCP-ng with TLS termination in the guest and preserved ACME state.

## What Changes

- Provision a separate website VM under the website AppRole.
- Attach a boot image and an independently retained labeled TFS disk.
- Use in-process ACME for the XCP-ng profile.
- Serve the local apex and its HTTPS `www` redirect from the permanent VM.
- Retire the temporary preview VM after the permanent site is verified.
- Build and publish boot VHDs through Bazel independently of VM provisioning.
- Have Terraform select the published boot VHD, attach both disks, and start the VM.

## Capabilities

### New Capabilities

- `website-nanos-vm`: XCP-ng website VM provisioning with persistent ACME state.

## Impact

Terraform manages the local VM and its disk attachments and power-on. Bazel publishes its boot VHD. The public website uses its Yandex deployment.
