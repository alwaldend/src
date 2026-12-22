## Context

Vast.ai can inject SSH into an Ubuntu container.

## Goals / Non-Goals

Support headless rendering without per-worker provisioning, a persistent server or a desktop.

## Decisions

The Ubuntu base owns the OCI pin, APT sources and one package lock for the release. Each image selects its runtime packages by label so extending the lock does not add libraries to existing images.

The toolchain strips the archive's versioned directory at extraction. The image preserves the distribution under `/opt/blender` and puts that directory on `PATH`.

The smoke command runs the built layout directly. The optional loader and the publisher use the repository and version in `images.json`. The publisher selects the manifest by digest through the artifact mirror.

## Risks / Trade-offs

A CPU smoke render can catch missing libraries. OptiX still requires a compatible host driver and GPU.
