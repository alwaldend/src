---
title: Image storage
description: Terraform configuration for the Yandex Cloud image bucket
tags:
  - terraform
---

The Images project manages its encrypted bucket and KMS key in the
`src-infra-images` folder. Terraform and Packer use the same bucket name
from the publishing configuration and authenticate through `src_infra_images`.
The bucket backend uses the AppRole’s own `tf_backend/publish` path.

## First publication

Review each Terraform plan and apply it in order before publishing.

1. `//infra/images/approle:tf` grants the Images role access to its folder credentials.
2. `//infra/yandex_cloud/org1/tf:tf` provisions the folder, service account and Vault credentials.
3. `//infra/images/publish/tf:tf` creates the bucket, KMS key and access bindings.

Use `bazel run <target>.plan` and `bazel run <target>.apply` for each step.
The organization plan should preserve all existing folders. The bucket plan
should create resources in fresh state. Stop if either plan proposes replacing
or deleting existing storage.

Run [the Fedora publishing command](../README.md) and verify the resulting
Compute Cloud image and retained disk. This creates a fresh copy from the
pinned disk. It leaves the previous bucket, key, objects and state untouched.
Inventory any other objects before retiring the previous storage separately.
