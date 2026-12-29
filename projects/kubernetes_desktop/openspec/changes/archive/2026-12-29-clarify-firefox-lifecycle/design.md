## Context

The catalog can list Firefox while no browser pod exists. Opening the
desktop entry runs a helper that submits a Job to the Kubernetes API.

## Goals / Non-Goals

Show how an installed launcher becomes a window on the virtual display.
Keep command details in the existing walkthrough.

## Decisions

Identify the components that own each step. Show the Wayland exchange
separately from the virtual GPU and storage paths.

## Risks / Trade-offs

Additional labels compete for space. Check the generated diagrams in
both site themes and at reduced widths.
