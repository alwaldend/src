## Context

The three pinned video tracks already share one timeline and have
their original window frames cropped away.

## Goals / Non-Goals

Give the full frame to the recorded content. Preserve the cut,
the soundtrack and the relative positions of the windows.

## Decisions

Fit QEMU to the full height at its native aspect ratio. Split the
remaining column to fit both complete terminal recordings. Use the
site’s dark colors for the background and thin dividers. Remove the
title, chapter navigation, window labels, animations and emphasis.

## Risks / Trade-offs

The guest display is black while the first command starts QEMU.
Check that the command stays visible and that long output fits.
