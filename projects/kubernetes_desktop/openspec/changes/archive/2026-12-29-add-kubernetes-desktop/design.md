## Context

The first target is a single QEMU guest. It hosts both Kubernetes and the
desktop, so application containers share the guest kernel.

## Goals / Non-Goals

Define the first desktop experiment. Leave the image build, cluster
configuration and application packaging for implementation work.

## Decisions

Name the project after Kubernetes so it can accommodate different node
operating systems. Keep the prototype scope in the README and link to it
from the shared project site.

## Risks / Trade-offs

Readers may expect a runnable image or offline boot. State the current
availability and the point at which the offline test begins.
