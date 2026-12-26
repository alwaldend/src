## Context

The pinned aosp_x86_64 product sets PRODUCT_DEVICE to generic_x86_64 and disables vendor image generation.

## Goals / Non-Goals

Build the system and vbmeta partitions. Desktop hardware integration and release signing remain separate.

## Decisions

Use the existing Soong build rule and share the graph target's product settings. Request systemimage and vbmetaimage in one invocation. Check the raw ext4 superblock and AVB header without mounting the images.

The graph target exports relocated Ninja files for inspection. The image
driver also needs the Kati environment, generated files and host tools in
the original output directory. Keep generation and execution together
until these inputs can be handed off independently of worker state.

Apply the generic product substitutions and absolute output path fixes
after checking the upstream commits. Include the patch contents in the
checkout identity so a patch edit invalidates cached image outputs.

## Risks / Trade-offs

The AVB check establishes internal consistency with development keys. It does not establish release trust or bootability. A complete build requires the full source checkout and substantial local storage.
