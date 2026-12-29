## Context

The launcher publishes a private session after the first apply. The image
server can already supply Firefox even when its launcher is absent.

## Goals / Non-Goals

Expose the pinned client and demonstrate a live catalog change in the VM.
Keep the full desktop as the default. Do not copy credentials to the host's
default kubeconfig or maintain a second set of manifests.

## Decisions

Filter labeled applications only during the optional initial deployment.
Reuse the active session and the client's validated endpoint for kubectl.
Show PodTemplates separately from running pods in the demonstration.

## Risks / Trade-offs

The session is privileged and temporary. Missing or incomplete sessions
must fail before invoking kubectl.
