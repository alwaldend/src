---
title: Images
date: 2026-12-11
description: Build and publication of infrastructure images
---

`infra/images` owns the build definitions and publishing workflows for
infrastructure images. The project currently provides a dedicated
[Vault AppRole](approle/README.md) and Bazel authentication configuration.

Future build and publishing targets can use `//infra/images:al` for Vault
authentication. The `//infra/images:vault` target runs Vault commands with the
same identity after the AppRole is provisioned.
