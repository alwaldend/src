---
title: Nix
description: Reusable Nix components and miscellaneous images
statuses:
  - maintenance
languages:
  - nix
---

This project owns shared Nix components and standalone images. For
example, a recovery ISO and a fleet disk image can use the same
diagnostic module. Keep the module and recovery ISO here. Put the fleet
image and its deployment settings in [infra/images](../../infra/images/README.md).

## Flake outputs

The flake has no external inputs. Both output sets start empty.

- Export reusable NixOS modules as `nixosModules.<name>`.
- Expose standalone images as `packages.<system>.<name>`, where
  `<system>` identifies the machine that builds the image.

Check the flake from the repository root with Nix and flakes enabled.

```sh
flake="path:$PWD/projects/nix"
nix flake check --offline --no-build "$flake"
nix eval --offline --json "$flake#nixosModules" --apply builtins.attrNames
nix eval --offline --json "$flake#packages" --apply builtins.attrNames
```

The `repo-nix` skill covers component placement, image builds and
verification on hosts with a per-user Nix store.
