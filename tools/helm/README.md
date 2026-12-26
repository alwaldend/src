---
title: Helm
description: Bazel rules for Helm
languages:
  - bzl
tags:
  - bzl_rules
  - helm
---

## Build a chart

Load the macros from `//tools/helm/rules:al_helm_chart.bzl`.

- `al_helm_chart_package` packages the files under `chart_dir` into a single
  archive named after the directory. Set `chart_name` to the name in Chart.yaml
  for the archive root. Pass packaged chart targets as `deps` to bundle them
  under `charts/`. See the [shared library example](../../projects/helm_charts/README.md#use-the-library).
- `al_helm_chart_source` exposes the files at their existing paths for
  directory consumers such as the FluxInstance release.

Both macros use `al_helm_chart` to map files and dependencies. Use that
rule directly with `package` to import an existing `.tgz`. Run the pinned
Helm CLI with `bazel run //tools/helm -- version`.

## Links

- Site: https://helm.sh
