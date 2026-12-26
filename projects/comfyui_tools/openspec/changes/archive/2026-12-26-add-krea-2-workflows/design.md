## Design

The Krea 2 family shares the Turbo INT8 ConvRot diffusion checkpoint, FP8 Qwen3-VL encoder and Qwen Image VAE. Style workflows also load the published adapter and pass each reference into a separate image input of the Qwen encoder. A single width and height control both the canvas and the style sampling shift. Every preset starts with eight Euler steps, the simple scheduler and CFG 1.

The image-to-image and blended-source paths reuse the shared source-image graph builder. Prompt sequences use the repository's panel prompt and export nodes, including its previous-panel sampler for chained generation. The profile installs these first-party nodes with the workflow files.

## Offline verification

The generated catalog contains ten editable graphs and ten matching Apps. Inspection of the generated JSON checked profile membership, App control and output wiring, source-image encoding, shared style conditioning, and the per-panel sample and export paths. GPU inference remains unverified.
