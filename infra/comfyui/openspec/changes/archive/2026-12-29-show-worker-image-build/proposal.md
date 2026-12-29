## Why

The diagram shows a registry pull without explaining how the worker image is built. It also points the SSH delivery directly at Traefik.

## What Changes

Show the shared Bazel layer macro, the Ubuntu image and the Docker Hub release. Route SSH delivery to the worker and show how Traefik starts.

## Capabilities

The diagram documents existing behavior.

## Impact

Only the ImageGen architecture diagram and its generated views change.
