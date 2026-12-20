---
title: MLOps 2026
date: 2026-10-04
description: MLOps course
statuses:
  - maintenance
languages:
  - py
  - bzl
---

## Course modules

- [Module 0](module_0/README.md) runs the song recommender, serves its HTTP and
  OpenAPI endpoints, and builds the recommendation model.
- [Module 2](module_2/README.md) trains a taxi-fare model and verifies that
  repeated runs produce reproducible predictions and metrics.
- [Module 3](module_3/README.md) serves taxi-fare predictions and deploys them
  to a VM through GitLab CI and systemd.

## GitLab

The [GitLab Terraform root](gitlab/README.md) configures the provider and
Vault-backed state for the course instance. Its runbook includes the token
setup and plan commands.

## Links

- [Yandex Practicum MLOps course](https://practicum.yandex.ru/mlops/)
- [Upstream course source](https://github.com/Yandex-Practicum/mlops-freetrack)
