## Context

The Images publisher preserves the upstream index digest and uses the
repository basename as the Forgejo package name.

## Goals / Non-Goals

Mirror only the images required for the native L2 deployment. Keep
publication independent of chart staging and cluster provisioning.

## Decisions

Use the existing upstream image inventory and the Images identity. Check
the two pins against the containers rendered by the upstream Helm chart.

## Risks / Trade-offs

The Forgejo packages are named `controller` and `speaker`. Check for tag
collisions before publication.
