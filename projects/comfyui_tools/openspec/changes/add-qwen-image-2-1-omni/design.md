## Context

The image-generation installer consumes the shared model registry and generated workflow catalog. Qwen-Image 2.1 already supplies the native ComfyUI encoder, reference conditioning, and Apps.

## Decisions

- Pin the publisher's ComfyUI FP8 safetensors checkpoint by Hugging Face revision and SHA-256. The native loader accepts this format and the model reuses the already pinned Qwen-Image 2.1 text encoder and VAE.
- Instantiate the Qwen-Image 2.1 workflow family for Omni with its own sampler preset and output directory. Set the negative prompt to a single space as recommended by the publisher. Keep the existing Qwen-Image 2.1 defaults.

## Validation

Check the generated graphs and installer configuration and exercise the packaged workflows against a disposable inventory. Confirm checkpoint loading and rendering separately on a GPU when live execution is authorized.
