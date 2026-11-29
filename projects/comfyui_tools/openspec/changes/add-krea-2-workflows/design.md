## Design

Both graphs use the same INT8 ConvRot diffusion checkpoint, the FP8 Qwen3-VL encoder and the existing Qwen Image VAE. This follows ComfyUI’s INT8 examples and avoids downloading a second Turbo checkpoint. The style graph applies the published reference adapter and uses indexed reference latents. It starts from an empty canvas with resolution-dependent sampling shift. The text graph uses the native Turbo shift. Both presets use eight Euler steps with the simple scheduler and CFG 1.

## Offline verification

Bazel generated all three workflow files. The generated graphs use all four profile assets through the matching loaders. The style graph connects the reference to the encoder and shares one width and height between the sampler shift and latent canvas. The App exposes the text graph controls and image output. GPU inference remains unverified.
