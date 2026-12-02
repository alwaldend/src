## Context

App Mode renders known media types and displays text literally. Graph DOM
widgets do not render in its Outputs view.

## Decisions

Use the native App image preview for a vertically stitched PNG and return a
separate file descriptor for the ZIP. Archive original PNGs, expanded prompts,
the submitted API graph, the editable workflow or App when submitted, and
available input references. The extracted archive includes an HTML overview
with image captions. Keep chained GIF workflows on their existing animation
output path.

Keep the reference-free default Apps. In Anima and MOSS-Image-heal, the
shared-source variants reuse one VAE-encoded upload and the multi-reference
variants blend two VAE-encoded sources for every prompt. The chained variants
reuse the existing GIF sampler loop with a noise-based first panel, fixed seed
and re-encoding of each decoded image for the following panel. They send still
images to the sequence exporter.
