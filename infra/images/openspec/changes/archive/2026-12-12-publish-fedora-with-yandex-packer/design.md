## Context

The pinned disk has a Proxmox-compatible ISO suffix. Yandex import selects
artifacts by the QCOW2 suffix.

## Goals / Non-Goals

Use the Images AppRole and its dedicated folder for the disk and Compute image.
Share the bucket name between Terraform and Packer through AL. Use fresh
state to avoid replacing or deleting the previous encrypted bucket.

## Decisions

Stage a QCOW2 link and use Artifice to pass it to Yandex import without
building a VM. Retain the uploaded object under its existing filename.

## Risks / Trade-offs

Build the pinned Yandex plugin from source with an isolated dependency set.
The local patch reuses the export path’s 30-minute download signature for
uploaded files and strips the query from diagnostics and artifact state.
Cleanup runs on return with a separate timeout, even after cancellation.
A process kill or IAM outage can still require manual key cleanup.
