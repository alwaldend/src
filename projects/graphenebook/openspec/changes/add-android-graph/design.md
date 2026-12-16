## Context

The pinned product list includes aosp_x86_64-trunk_staging-eng. Hardware selection remains open.

## Goals / Non-Goals

Generate the combined graph with the platform driver. Do not execute image actions.

## Decisions

Use the release's generic x86-64 product and request Soong and Kati with final Ninja execution disabled. Retain the graph as an inspection artifact. Use the same locked checkout for all stages.

## Risks / Trade-offs

The platform build must see the whole source tree, including nested Bazel packages. The graph layout and shard count depend on the Android release.
