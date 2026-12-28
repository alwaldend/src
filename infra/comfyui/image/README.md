---
title: ComfyUI worker
description: Versioned Linux AMD64 worker for personal and evaluation rentals
---

One Linux AMD64 image serves every [model profile](../tf_setup/README.md#download-models).
The [release](images.json) supplies both registry tags. Change the release
revision whenever the packaged inputs change. The Docker Hub tag selects
the worker for both Terraform and the evaluator.

## Build and verify

[![Bazel adds zstd layers to Ubuntu 24.04. The Vast.ai host pulls the tagged worker from Docker Hub and serves ComfyUI through Traefik.](../docs/assets/architecture.svg)](../docs/assets/architecture.svg)

The shared [`oci_layer` macro](../../../tools/oci/README.md) compresses the
worker files with Zstandard. The Ubuntu base keeps its original layers.
The worker downloads the selected model weights when the rental starts.

```sh
bazel build //infra/comfyui/image:image //infra/comfyui/image:publish_inventory
bazel test //infra/comfyui/image:worker_test //infra/comfyui/image:publication_test
```

The worker test unpacks the actual asset layers and stages every profile.
It records workflow counts in `profiles.json` in the test outputs. The
publication test compares the inventory digest with the local OCI manifest.
Run `bazel run //infra/comfyui/image:smoke` to check the Ubuntu layers,
excluded payloads, Python imports, offline CPU startup and SSH login with
Podman. These checks require no rental credentials or GPU. The optional
`:load` target loads the tagged image locally.

For a separately authorized rollout, create the
[Docker Hub repository](../../docker/README.md) before publishing.
Use `:publish_dockerhub` for Docker Hub or `:publish` for Forgejo through the
[Images publishers](../../images/README.md). Verify the release before renting.
A new image or model selection can replace a running instance.

## Contents and startup

The [shared Ubuntu base](../../images/README.md#base-images) supplies the
filesystem. Bazel adds locked Ubuntu packages for Python 3.12, OpenSSH and
native libraries, the [ComfyUI source](../../../third_party/com_github_comfy_org_comfyui/README.md),
and [locked Python packages](uv.lock) for Linux AMD64.
PyTorch 2.10.0 and torchvision 0.25.0 use the CUDA 13.0 runtime wheels.
The [shared offer filters](../../../projects/tf_modules/vastai_offer/README.md)
select compatible hosts.
The image omits the CUDA toolkit, sample checkpoint, notebooks, upstream
workflow media and package caches. PyTorch and its runtime libraries
account for most of the download.

The remaining layers contain the profile catalog, Traefik, repository nodes,
the pinned [RES4LYF](../../../third_party/com_github_clownsharkbatwing_res4lyf/README.md)
and [IPAdapter](../../../third_party/com_github_cubiq_comfyui_ipadapter_plus/README.md) archives, tag search,
Anima control, OpenPoses and Video2X. Only profiles using RES4LYF enable its
[separate import tree](res4lyf/uv.lock). The image contains no
profile weights, rental logins, model tokens or private keys.

## Update Python dependencies

The [worker manifest](pyproject.toml) selects the CUDA 13 PyTorch index and
excludes sample workflow media. The [RES4LYF manifest](res4lyf/pyproject.toml)
resolves separately because the two environments pin different NumPy versions.
Both restrict resolution to Python 3.12 on Linux x86-64.

Run the relevant target and review the generated lock. Only lock resolution
needs network access to the package indexes.

```sh
bazel run //infra/comfyui/image:uv_lock.update
bazel run //infra/comfyui/image/res4lyf:uv_lock.update
```

Bazel reads each native lock through `pip.parse`. The worker platform
selects Python 3.12 for the installed files in the CUDA, PyTorch and
application layers. Run the smoke
test after a lock change to check both import paths and the packaged backend.

## Worker startup

Vast entrypoint mode passes the profile and direct port mappings in the
[Docker options](../docker_options.tftpl). The worker validates the account
key in `SSH_PUBLIC_KEY`, creates a host key on first start and logs its
fingerprint. OpenSSH allows public-key root login and local forwarding
to the loopback backend. The controller delivers gated credentials over
verified SSH. The worker downloads only the selected models. It verifies
published SHA-256 values, strips authorization on redirects and installs
completed files atomically.
ComfyUI runs directly from the image with a separate workspace. Startup links
the selected modules and preserves existing workflow edits and uploads.
It writes each new workflow or pose to a temporary file in the destination
directory, then links the complete file into place. A failed write can be
retried on restart.

The service listens on loopback with offline mode and an explicit node
allowlist. The worker checks `/object_info` and waits for TLS delivery before
starting Traefik on port 7860. The [SSH installer](../install_tls.sh) sends
the Alwaldend IP certificate, issuer, key, bcrypt login and any gated token
to `worker install-tls` on standard input. The mode-0600 token file stays
outside the watched directory. The installer checks the key pair and login
format, then atomically renames a mode-0600 file into Traefik's watched
directory. Clients verify the server issuer and IP. Renewal leaves the
running ComfyUI process in place.

[Traefik](traefik.yaml.tmpl) requires Basic authentication for
all paths, including WebSocket upgrades, and removes the Authorization header
before forwarding requests. No package manager, Git checkout or separate
configuration service runs at startup.
