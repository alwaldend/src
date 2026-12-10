## Design

Use BF16 for the Design diffusion model and VAE and INT8 for the Ling encoder.
Layer decomposition uses its companion INT8 checkpoint and encoder. Keep
generation and editing on native Ming conditioning and reuse the existing
sequence exporter. Use the first reference's scaled aspect ratio for edits
and align the sampled dimensions with that reference.

Provide an editable graph and a linear App for each operation. Use a single
image per sampling invocation and enable 2K generation by default. Layer
decomposition uses a 1-megapixel working canvas. Check packaging and graph
contracts offline.

The graph review checked the model ports against ComfyUI v0.44.0. The flow
sampling patch uses the existing normalized-timestep implementation and the
published shift of 6. The layer graph passes reference latents to both guidance
branches, then batches sampled frames for independent VAE decoding.
