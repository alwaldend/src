## Design

The existing Ansible selector resolves the `anima` profile from the shared model catalog. Managed installation stages the public checkpoint, Qwen3 0.6B text encoder, shared Qwen Image VAE, Prompt Sequence node and six saved files. The profile uses the current rental image and hardware configuration. Verify packaging with the local Ansible fixture.

## Offline verification

The packaged Ansible fixture installed all six Anima workflow and App files
with their contents preserved. The generated configuration maps the three
assets to the diffusion-model, text-encoder and VAE directories. The fixture
stages Anima workflows without downloading the model weights.
