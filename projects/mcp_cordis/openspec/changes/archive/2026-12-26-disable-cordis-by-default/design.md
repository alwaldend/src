## Context

Cordis is the only remaining entry in the project Codex configuration.

## Goals / Non-Goals

Stop automatic startup and routing. Leave the standalone server intact.

## Decisions

Remove the project configuration file. The standalone launcher remains
available to clients that register it independently.

## Risks / Trade-offs

Network diagnostics through Cordis require opting in. Existing clients can
retain their connection until they restart.
