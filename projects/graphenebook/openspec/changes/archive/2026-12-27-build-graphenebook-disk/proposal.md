## Why

GrapheneBook produces separate Android images and an EFI System Partition.
A virtual machine with a conventional disk interface needs one partitioned file.

## What Changes

Assemble and verify a raw GPT disk from the desktop and ESP targets.
Group the two image builders in a project-local tool and keep the
development launcher separate. Give the images project-local Bazel rules
and share the repeated product, launch and test wiring.

## Capabilities

### Modified Capabilities

- `android-image` gains a standalone disk artifact for development.

## Impact

Disk assembly is opt-in. The Cuttlefish launch path and Android builds stay unchanged.
