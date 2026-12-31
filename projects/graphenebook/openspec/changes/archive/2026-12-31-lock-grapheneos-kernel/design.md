## Context

The Android release contains a prebuilt kernel. Its separate kernel manifest
also contains tools that GrapheneBook already gets from Android.

## Goals / Non-Goals

Use the release's source without changing the existing Kbuild configuration.

## Decisions

Select the common kernel by name. Use an independent Repo lock and overlay
the project's Kleaf package with a filegroup for the Bazel action.

## Risks / Trade-offs

Keep both parent manifests on the same release. A separate lock lets
developers update and check kernel pins without syncing Android.
