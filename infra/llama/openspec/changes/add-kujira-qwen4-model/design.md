## Context

The rental forwards Terraform's `model` input to the Vast image as
`LLAMA_MODEL`. The image passes that value to the native Hugging Face loader.

## Decisions

Track the default model profile and the named model definitions in
`infra/llama/deployment.json`, following the adjacent image generation project's
deployment configuration. Each profile has separate repository and quantization
fields. Resolve the existing model input against the profile names and assemble
the native loader identifier from the selected profile. Forward custom Hugging
Face identifiers directly. Use the quantization shown in Kujira's Hugging Face
llama.cpp example.

## Risks / Trade-offs

The selected quantization is distributed in two shards. The pinned image must
support Qwen4 and its embedding loading requirements. A model change alters
the first-boot script and requires replacement of an existing rental.
