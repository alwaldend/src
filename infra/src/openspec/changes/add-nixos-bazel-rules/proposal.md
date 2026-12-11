## Why

Repository packages need a Bazel integration for artifacts produced by a
NixOS flake, including bootable images.

## What Changes

- Pin the upstream `rules_nixpkgs_core` Bazel module.
- Document how an image owner exposes a locked flake's ISO output to Bazel.

## Impact

The root Bazel workspace gains an opt-in repository extension. Each image
owner supplies its own flake and lock file, and fetching its image requires Nix.
