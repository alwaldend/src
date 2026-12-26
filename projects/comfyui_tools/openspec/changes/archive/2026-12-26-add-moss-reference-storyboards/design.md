## Context

The pinned ComfyUI edit node accepts ordered image inputs and encodes each reference through the VAE. The existing blend App starts from a single mixed latent.

## Goals / Non-Goals

Provide shared editing, four-reference sequences and a skeleton-guided alternative. The user selects an approved continuity image. Automatic acceptance of generated images is outside scope.

## Decisions

Use the native MOSS edit adapter with the same four ordered references on both branches. Reuse Prompt Sequence for individual panel prompts, shared instructions and exports. For skeleton guidance, use the SFT pose adapter in a first pass and substitute its decoded image for the first edit reference. Keep the edit checkpoint selectable independently. Preserve existing workflows and the Heal blend App.

## Risks / Trade-offs

Check for missing assets, changed legacy links, reordered or merged references, an inadvertently shared pose checkpoint, and incorrect prompt or export connections. Compare subject details, framing and pose on rendered panels. Adapter compatibility and visual fidelity need separate evidence.

## Station trial

The [installation trial](../../../../../../infra/image_gen/openspec/changes/archive/2026-12-26-add-moss-reference-storyboards/design.md)
used original illustrations of a snowy platform, a traveler, a watercolor
train and a red suitcase. The two sequence prompts asked for a seated
traveler and a standing traveler extending an arm.

- With seed 42, 22 Euler steps and four one-megapixel images, both Heal
  and SFT merged the traveler with the scenery. The exported API graphs
  retained all four inputs on both branches. The prompt manifest contained
  two different actions.
- Reducing images 2–4 to a quarter megapixel each made the actions legible
  with Heal. The traveler lost her glasses and yellow coat. Describing
  her glasses, hair, cap, coat, boots and suitcase in the shared text
  restored those features. The text App uses smaller secondary images and
  illustrates that prompt structure. Its default 30-step run produced
  distinct waving and reading panels with similar framing. The hat shape,
  coat fasteners and suitcase proportions changed.
- The pose App kept the full-size references. With the suitcase requested
  only during the edit, both 22-step outputs omitted it. At 30 steps per
  pass with the costume and suitcase also described in the pose prompt,
  the seated and standing illustrations shared the distinctive outfit and
  marked suitcase. The suitcase moved across the frame. A third, jumping
  pose used the seated result in slot 4 and retained the costume colors
  and suitcase. The bench and architecture moved and the star shape varied.

These are observations from one scene. The changes to pose prompting and
step count were tested together. They do not establish which caused the
improvement or that a given reference will transfer exactly.

## Pose and style comparison

Two more poses used the same character, a night city and a jeweled clasp.
Adding three quality tags changed hair highlights and fabric folds.
Comparing the saved graphs confirmed that only the two positive prompts
changed within each pair. The tags did not resolve facial differences
between poses. Changing the portrait, setting references and descriptions
together produced a more muted oil painting with strong texture in the
background. These tests used the same seed and 30 steps per pass.
