## Context

The terminal recordings use light text on black. The render blends them
onto the site's dark canvas. A white background hides every glyph.

## Goals / Non-Goals

Detect blank and washed-out terminals without changing the composition.

## Decisions

Measure text contrast at the source glyph positions independently of
the blend calculation. Keep the existing frame and text comparisons.

## Risks / Trade-offs

Compression and scaling soften small glyphs. Allow for that loss and
check the real export alongside deliberately obscured terminals.
