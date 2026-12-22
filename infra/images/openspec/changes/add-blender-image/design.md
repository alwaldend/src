## Context

Vast.ai can inject SSH into an Ubuntu container.

## Goals / Non-Goals

Support headless rendering without per-worker provisioning, a persistent server or a desktop.

## Decisions

Keep only fully qualified tags in the local release configuration. Generate the publication inventory from the single manifest in the Bazel OCI layout. The upstream Ubuntu pin stays in its module declaration. Select the destination independently so each invocation needs credentials for only one registry.

Publish the Ubuntu base and Blender worker to Docker Hub. Keep the existing Forgejo flow for upstream mirrors.

The Ubuntu base owns the OCI pin, APT sources and one package lock for the release. Each image selects its runtime packages by label so extending the lock does not add libraries to existing images.

The toolchain strips the archive's versioned directory at extraction. The image preserves the distribution under `/opt/blender` and puts that directory on `PATH`.

The smoke command runs the built layout directly. The optional loader and the publisher use the repository and version in `images.json`. The publisher selects the manifest by digest through the artifact mirror.

## Risks / Trade-offs

A CPU smoke render can catch missing libraries. OptiX still requires a compatible host driver and GPU.
