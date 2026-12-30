## Why

Harbor's pinned upstream archive should be usable as a Helm dependency without each application wrapping the download.

## What Changes

Expose the existing download as a packaged Helm chart in its third-party package. Preserve the archive bytes and the publisher's input label.

## Capabilities

The change reorganizes Bazel packaging. Runtime behavior and the upstream version stay the same.

## Impact

Build the chart and its existing publisher offline. Deployment configuration stays with the application.
