## Design

Use the native Anima loaders and Euler/simple sampling from the ComfyUI example. Reuse the existing Qwen VAE after verifying its publisher digest matches the Anima copy. Use the same sampler and decoder for all three workflows. The image-to-image variant replaces the empty latent with a resized, VAE-encoded source image. The prompt sequence uses the existing first-party Prompt Sequence node for ordered saves and shared conditioning.

Package the graph and App views from the same source for each workflow. Verify the generated graphs and controls offline. GPU inference requires a separate run.

## Offline verification

The generated graphs use all three profile assets, with matching port types and
reciprocal links. Each App exposes its graph's controls and image output.
The generated sequence preset expanded to three ordered prompts and three
numbered filenames through the existing Prompt Sequence node.
