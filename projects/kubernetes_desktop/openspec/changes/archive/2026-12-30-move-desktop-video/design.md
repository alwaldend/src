## Context

The rendering inputs already exist under immutable keys. A package-relative
manifest would look up new keys after the move.

## Goals / Non-Goals

Keep the source beside the landing content without embedding the film
or making the site build depend on a render.

## Decisions

Use explicit file pins for the four existing objects. Keep the same
composition, output name and decoded-frame checks. Move the build
instructions to the desktop guide.

## Risks / Trade-offs

Check the inputs against their previous digests and compare the export
with the original. Check the site for accidental inclusion of the video.
