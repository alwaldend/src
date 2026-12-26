## Context

App Mode renders known media types and displays text literally. Graph DOM
widgets do not render in its Outputs view.

## Decisions

Use native App image outputs for the first original PNG as a standalone
thumbnail and for the vertical scroll image. Return a file descriptor for the
ZIP. Give the exporter a separate list of sequence entries to caption each
image above its pixels, excluding shared context. Archive original PNGs,
expanded prompts, the submitted API graph, the editable workflow or App when submitted, and
available input references. The extracted archive includes an HTML overview
with image captions. Keep chained GIF workflows on their existing animation
output path.

Keep the reference-free default Apps. In Anima and MOSS-Image-heal, the
shared-source variants reuse one VAE-encoded upload and the multi-reference
variants blend two VAE-encoded sources for every prompt. The chained variants
reuse the existing GIF sampler loop with a noise-based first panel, fixed seed
and re-encoding of each decoded image for the following panel. Their output node
passes decoded panels directly to the shared exporter. This removes the
separate image socket from the chained App. Its denoise widget uses a step of
0.01 for edits after the first panel.
