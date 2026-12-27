## Context

The Linux x86-64 Cuttlefish package already contains simg2img.

## Goals / Non-Goals

Supply the converter to GrapheneBook without host installation.

## Decisions

Use the existing binary toolchain and package visibility pattern.

## Risks / Trade-offs

The converter writes a new raw file. Test it with the desktop images and
keep the originals read-only.
