## Context

The launcher copies build outputs into a private session. The viewer and
Android have separate outbound connections in the default mode.

## Goals / Non-Goals

Show the session boundary and how a developer accesses the guest. Keep
host prerequisites and command examples in the surrounding text.

## Decisions

Separate the launch sequence from the online network paths. Render both
diagrams in each site theme and publish the SVGs through the existing
project documentation target.

## Risks / Trade-offs

A diagram can drift from the launcher. Check the client selection, guest
setup and network paths against the implementation when updating it.
