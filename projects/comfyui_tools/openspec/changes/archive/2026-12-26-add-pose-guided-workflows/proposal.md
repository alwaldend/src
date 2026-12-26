## Why

The existing OpenPoses collection supplies skeleton PNGs. Anima Base v1 and
MOSS-Image SFT need model-specific conditioning to generate an image from one.

## What Changes

- Provide a pose-guided workflow and matching App for each of the two models.
- Expose a pose image and a prompt, using a deployed PNG as the initial example.
- Add a separate workflow and App for each profile that also accepts a character reference.
- Expand the existing ComfyUI experiment skill into the `repo-image-gen` guide for rental, application setup, rendering and evaluation.

## Capabilities

### New Capabilities

- `pose-guided-generation` supplies the two workflow definitions.

## Impact

Workflow generators, the model catalog and ComfyUI usage documentation.
