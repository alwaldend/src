## Context

The pinned aosp_x86_64 product sets PRODUCT_DEVICE to generic_x86_64 and disables vendor image generation.

## Goals / Non-Goals

Build the system and vbmeta partitions. Desktop hardware integration and release signing remain separate.

## Decisions

Use the existing Soong build rule and share the graph target's product settings. Request systemimage and vbmetaimage in one invocation. Check the raw ext4 superblock and AVB header without mounting the images.

## Risks / Trade-offs

The smoke test checks formats only. A complete build requires the full source checkout and substantial local storage.
