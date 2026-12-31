## Context

The NDK rule requires a local installation as soon as Bazel resolves the registered toolchains.

## Goals / Non-Goals

Allow the installer and unrelated builds to work on a fresh machine. Preserve explicit SDK and NDK dependencies.

## Decisions

Keep the module extensions and their settings. The Android rules already register their SDK and provide a fallback when its path is unset. Enable the NDK through the root `al_android` configuration. Hosts can supply local paths under the same name.

## Risks / Trade-offs

Native Android builds need the flag after the module change. Configure the managed accounts before switching their workspaces. Check both the CLI and the managed settings with an ARM64 target.
