---
title: vLLM-Omni
date: 2026-12-14
description: Vault credentials for vLLM-Omni on Vast.ai
---

This project manages access to Vast.ai for
[vLLM-Omni](https://github.com/vllm-project/vllm-omni). The
`src_infra_vllm` AppRole has its own Terraform state path and
receives a dedicated team key through the Vast.ai rental group.

Follow the [credential setup instructions](approle/README.md) to provision
access. Applying these credential roots does not rent a GPU.
