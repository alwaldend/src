## Why

The MiniMax H3 profile needs reference-conditioned generation for guiding a new video with images, motion, and audio.

## What Changes

- Package a native MiniMax H3 Reference-to-Video workflow with full and four-step Turbo sampling.
- Register the Ref2VA checkpoint and Turbo LoRA in the MiniMax H3 profile and reuse its existing encoder and VAEs.

## Capabilities

### New Capabilities

- `minimax-h3-reference-to-video` packages a native reference-conditioned video workflow with stereo audio.

### Modified Capabilities

## Impact

The existing profile installs about 23 GB of additional weights alongside the FL2VA workflows.

## Reference-conditioned shot sequence

Add a workflow and App for directing several consecutive shots from two shared picture references and a multiline prompt.
