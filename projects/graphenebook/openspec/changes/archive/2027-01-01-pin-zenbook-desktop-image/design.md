## Context

The portable raw disk has its own GPT. The copy on a physical USB drive has
a partition table tailored to that device.

## Goals / Non-Goals

Retrieve the portable disk without the Android toolchain. Preserve the existing
source build and its output path.

## Decisions

Use the repository bucket extension to verify the SHA-256 pin. A manual
Skylib copy rule exposes the image under a separate prebuilt directory and
can symlink the cached file.

## Risks / Trade-offs

Target wildcards skip the download. Repository-wide fetches with `--all`
can still request every bucket pin.
