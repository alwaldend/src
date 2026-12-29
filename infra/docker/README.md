---
title: Docker Hub
date: 2026-12-22
description: Public Docker Hub repositories for the alwaldend organization
---

Terraform manages `alwaldend/blender`, `alwaldend/base_ubuntu`,
`alwaldend/infra_comfyui` and `alwaldend/infra_llama` on Docker Hub.

Add entries to the `repositories` object in `infra/docker/config.json`.
A value of `{}` creates a **public** repository. Use `{"private": true}`
for a private repository. Both `description` and `full_description` are optional.
Use a single name without the organization prefix or slashes.

Terraform guards managed repositories against destruction. Image publishing,
tags, teams and unlisted repositories remain outside this root.

## Image publishers

The internal Vault group `src_infra_docker_writers` grants read access to
`alwaldend.com/vault1/approles/src_infra_docker/writer` on the `secrets` mount.
The record contains the Docker ID in `username` and the upload token in `token`.
The Images entity (`src_infra_images`) is the sole member. The Docker AppRole
root owns membership.
Docker Hub controls which repositories the token can push to.

## Operator workflow

1. Bootstrap the dedicated Vault role through
   `//infra/docker/approle:tf.apply` with the Vault administrator configuration.
2. Store `username` and `token` in the Vault secrets mount at
   `alwaldend.com/vault1/approles/src_infra_docker/docker`. Use a Docker Hub
   identity authorized to administer these repositories. AL supplies the provider
   environment and the component's Vault HTTP state backend.
3. Run `bazel run //infra/docker/tf:tf.plan`. The first plan should create
   the configured public repositories. Investigate any replacement, visibility change
   or unexpected metadata change before proceeding.
4. For an authorized deployment run `bazel run //infra/docker/tf:tf.apply`
   and review its interactive plan. Confirm a subsequent plan shows no drift.

Run `bazel test //infra/docker/...` for offline validation, including a
mocked provider plan. These checks require no Docker Hub or Vault login.
