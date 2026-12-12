## Context

The project already pins the upstream disks. Importing Fedora into Compute
requires a private download link but no guest customization.

## Goals / Non-Goals

Keep prepared XCP-ng imports, storage, state and credentials intact.
This change does not authorize publication or infrastructure changes.

## Decisions

Use the shared Go publisher with the managed static key for upload and
a 30-minute signed GET. Exchange the authorized service account key for an
IAM token and wait for the Compute operation. Keep the existing family.
Use the upstream QCOW2 filename without the Proxmox ISO suffix. Existing
objects remain untouched. The Fedora definition declares its disk and
family to an executable Bazel rule. Disk and OCI rules share a launcher.
Each definition supplies its AL configuration. Only the disk rule needs
the publisher and AWS CLI for Yandex Cloud. Keep the Terraform root and AL
configuration together in yc/ and retain the existing Vault backend path.

## Risks / Trade-offs

Check upload failure, private signing, operation failure, timeouts and
non-ready results offline. A failed import can leave the retained object.
Keep service responses and signed queries out of diagnostic output.
