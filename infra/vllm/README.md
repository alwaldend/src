---
title: vLLM-Omni
date: 2026-12-14
description: Single-GPU Vast.ai rental for vLLM-Omni over SSH
---

This project manages access to Vast.ai for
[vLLM-Omni](https://github.com/vllm-project/vllm-omni). The
`src_infra_vllm` AppRole has its own Terraform state path and
receives a dedicated team key through the Vast.ai rental group.

Follow the [credential setup instructions](approle/README.md) to provision
access. Applying these credential roots does not rent a GPU.

Choose model and hardware profiles in [deployment.json](deployment.json).
Use the [rental runbook](tf_setup/README.md) to start a public model on a
verified GPU, forward the loopback API over SSH and release the instance.
The container receives neither the team API key nor a Vault token.
