## Context

The GSI disables vendor image production. The locked Cuttlefish desktop
product supplies a vendor partition, first-stage mount configuration and
a dynamic partition layout.

## Goals / Non-Goals

Expose the desktop build and a faster graph check. Keep the existing GSI
and kernel paths. Running a desktop session and creating PC installation
media are separate work.

## Decisions

Use the existing graph and build rules with a shared desktop configuration.
Use the combined Soong and Kati graph for both. Check real file outputs,
including the vendor files needed after switching root. Verify the image
selection against Cuttlefish's required image list.

## Risks / Trade-offs

Android can defer missing dependency errors to Ninja execution. Inspect
the actions reachable from the selected goals before a full build. A graph
test establishes build rules and cannot establish successful compilation
or boot.
