## Context

The Android checkout defines the host tools and desktop profile together.

## Goals / Non-Goals

Produce and test the archive locally. Installation, host configuration and
virtual device startup are outside this build.

## Decisions

Use the existing Soong rule with the desktop settings and the upstream
`hosttar` goal. Export its installed archive so callers avoid Soong's
private intermediate paths. Keep the guest image target independent.

## Risks / Trade-offs

The worker separates different goals, so the first host build needs its
own intermediates. A successful archive build alone cannot establish
that the launcher and desktop configuration were packaged together.
