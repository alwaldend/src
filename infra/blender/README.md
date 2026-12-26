---
title: Blender
date: 2026-12-23
description: Headless Blender rendering over SSH on a Vast.ai GPU
---

Rent one verified datacenter GPU with at least 32 GiB of VRAM. The
[Ubuntu image](image/README.md) includes Blender and its runtime. Copy the
scene and its assets to the host, run Cycles over SSH and download the result
before releasing the rental.

[![AL reads the Vast.ai API key from Vault for Terraform. The GPU host pulls the Blender image from Docker Hub. The dev machine uploads the scene and assets, starts Cycles over SSH and downloads the frames.](docs/assets/architecture.svg)](docs/assets/architecture.svg)

Dotted arrows show rental setup and release. Solid arrows follow the render
command and files. The dev machine starts both SCP transfers over direct SSH.

For initial setup, follow the [Vault rollout](approle/README.md). For each
render, follow the [rental workflow](tf_setup/README.md).
