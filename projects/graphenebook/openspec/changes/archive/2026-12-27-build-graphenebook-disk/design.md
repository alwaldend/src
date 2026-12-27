## Context

The pinned Cuttlefish EFI flow defines a 19-partition layout. Both super and
userdata use the Android sparse container format.

## Goals / Non-Goals

Produce a reproducible raw disk without mounts, root access or changes to
the input images. Firmware configuration and boot testing are separate work.

## Decisions

Follow the partition order and alignment in Cuttlefish's disk_flags.cc and
image_aggregator.cc. Use the desktop boot chain in both slots. Expand sparse
files with the bundled simg2img, leave zero regions as holes and write both
GPT copies with deterministic identifiers.

Use one Go executable in `tools/build` with `esp` and `disk` subcommands.
Each Bazel target still declares its own inputs and output. The launcher
in `tools/dev` stays independent so edits to the viewer or networking
do not invalidate the image actions.

Pass files directly to the image actions through Bazel's argument API.
Keep product settings and artifact lists in the BUILD file. Local macros
bind these settings to the existing Soong rules and derive test and
launcher arguments from their declared data.

## Risks / Trade-offs

The logical disk exceeds 16 GiB. Keep temporary images separate from source
artifacts and verify the resulting partitions against the inputs. A valid
disk layout alone cannot establish that firmware will boot the guest.
