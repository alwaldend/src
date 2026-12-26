---
title: Repository Blender evaluations
---

# Repository Blender evaluations

These cases cover pinned Bazel execution, background and foreground selection,
task-owned outputs, source preservation and deliverable verification. They
include the explicitly requested Flatpak exception for a disposable live MCP
host with pinned batch verification.

Creative cases test how an agent compares references, distinguishes
occlusion from penetration during a gesture, judges motion and sound when
cue timing already matches, and detects changes to the intended look when
moving from a preview to the final render.

Vast.ai cases cover host trust, GPU selection, recovery after a disconnect
and finishing a caption edit from downloaded frames.

The offline Bazel target validates the Promptfoo configuration, cases, and
staged skill without making a model call. A live behavioral target is omitted
because representative cases require Blender, Bazel, writable `.blend`
fixtures, GUI/MCP state for interactive operators, image inspection and
playback with sound. The rental cases would also need a controlled SSH
endpoint and a way to observe GPU use and rental state without billing.
Configuration validation does not prove those runtime behaviors or artistic
quality.
