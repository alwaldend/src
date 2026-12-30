## Context

The project uses the Ubuntu Noble base and Mozilla package already pinned in
the workspace. GNOME also needs accounts, service links and generated data
that package extraction alone does not provide.

## Goals / Non-Goals

Build the two images independently with the existing Bazel OCI rules. Preserve
the live deployment, local Wayland display, browser profile and guest network.
Registry publication and offline Kubernetes bootstrap are out of scope.

## Decisions

- Pin the Ubuntu runtime using the package set from the working guest. Share
  the common files and keep GNOME services and Mozilla Firefox separate.
- Declare configuration files, application binaries and permissions in layers.
  Initialize any required runtime state before the relevant session starts.
- Read development image names at the cache boundary. Copy the original
  content by digest without rebuilding or pushing the images.

## Risks / Trade-offs

Unpacking packages can leave generated files absent. Exercise GNOME, Settings,
a real Firefox profile and the network in a fresh guest. Compare image
digests and package sets with the declared inputs.
