## Context

ComfyUI 0.44.0 provides native Ref2VA conditioning. The existing MiniMax H3
profile installs the shared encoder and both audio and video VAEs.

## Goals

Make the upstream reference-to-video modes available in the installed workflow
library through the existing model selector.

## Decisions

- Extend the FL2VA graph's sampling, decode, and save path with native Ref2VA
  conditioning and two prewired reference image inputs. The node can accept
  additional images, videos, and audio in ComfyUI.
- Use one Turbo toggle to select the LoRA and four steps together. Use the full
  20-step path by default.
- Pin the additional weights to the same Comfy-Org revision as the current H3
  bundle and verify their publisher SHA-256 checksums during download.

## Risks / Trade-offs

The two additional weights consume about 23 GB. A live GPU run is required to
measure peak memory and generation performance.

## Verification

Bazel generated the workflow and packaged it with the Ansible profile. The
packaged graph has SHA-256
`3d5e99cd2b4e7768a0253a020c7ed7651d1c18be652b5a08c885dbc40d8db9a1`.
Inspection confirmed the two reference inputs, shared encoder and VAEs, Turbo
switch and step counts, and stereo MP4 output wiring. Both FL2VA workflows
still select the original denoiser. The packaged profile maps all six weights
to the existing installer.

## Reference-conditioned shot sequence

Resolve both pictures in stable upload order on each iteration. Generate the opening shot from the references and its prompt. For subsequent shots, add the preceding shot’s last frame as an H3 guide at frame zero. Collect the clips and stereo audio through the existing prompt-sequence loop.
