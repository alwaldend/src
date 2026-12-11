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

The plugin can leave a temporary access key behind on failure. Document the
required permissions and recovery check.
