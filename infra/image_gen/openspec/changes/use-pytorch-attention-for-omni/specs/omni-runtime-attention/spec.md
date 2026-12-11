## Purpose

Run the Omni profile's masked attention on the managed Blackwell rental.

## ADDED Requirements

### Requirement: Compatible Omni attention backend

The Omni deployment SHALL select the native PyTorch cross-attention backend.

#### Scenario: Apply the Omni profile

- **WHEN** an operator applies `qwen-image-2-1-omni` to an initialized image-generation rental
- **THEN** the managed ComfyUI service uses PyTorch cross-attention and can render the packaged text-to-image workflow on the RTX PRO 5000 Blackwell.
