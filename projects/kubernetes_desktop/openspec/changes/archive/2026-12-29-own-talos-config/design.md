## Context

The cached image contains public settings. NoCloud loads a complete
machine configuration that supersedes the early documents.

## Goals / Non-Goals

Keep Talos configuration private to the Talos package and keep credentials
out of build outputs. Retain the disposable guest and isolated networking.

## Decisions

Define the disk and seed inputs together under `talos/`. Use the pinned
client to apply the single-node patch to the desktop documents for the
public disk. Reapply both files to the freshly generated control plane
so the patch removes its default scheduling taint. QEMU attaches the seed
read-only and removes its temporary directory on exit.

## Risks / Trade-offs

The scheduling patch requires a generated control plane. A credentials-only
YAML fragment would not supply a valid machine configuration.
