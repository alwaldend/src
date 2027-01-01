---
title: Nix
description: Reusable Nix components and miscellaneous images
statuses:
  - active
languages:
  - nix
---

This project owns shared Nix components and standalone images. For
example, a recovery ISO and a fleet disk image can use the same
diagnostic module. Keep the module and recovery ISO here. Put the fleet
image and its deployment settings in [infra/images](../../infra/images/README.md).

## Flake outputs

The flake uses the consuming system's Nixpkgs. It has no external flake
inputs. The package set is empty.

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

## ASUS Zenbook A14 UX3407NA

Import the module in an ARM64 NixOS configuration. For example, when
the flake above is available as `inputs.shared`, add this entry to
the system's `modules` list.

```nix
inputs.shared.nixosModules.asus_zenbook_a14_ux3407na
```

The [Linux device tree](https://linux.googlesource.com/linux/kernel/git/torvalds/linux/+/refs/heads/master/arch/arm64/boot/dts/qcom/glymur-asus-zenbook-a14-ux3407na.dts)
requests four ASUS-specific audio and compute DSP files. Linux firmware
20261224 has generic Glymur firmware at different paths with different
contents. The module uses both sources.

- The [ASUS board support package](../../third_party/com_asus_ux3407na/README.md)
  supplies 14 files for the DSPs, video, Wi-Fi board and Bluetooth.
  Nix verifies the download and extracts the files without running
  the Windows installer. ASUS files take priority at overlapping paths.
- `linux-firmware` supplies the QCC2072 Wi-Fi runtime and board database,
  UX3407NA audio topology, GPU and USB4 firmware.

The initrd includes the ASUS files and QCC2072 runtime and database.
The consumer chooses the kernel, device tree and drivers. This module
installs Linux firmware files and leaves the laptop's UEFI unchanged.

### Verify the firmware

Use an ARM64 builder or an x86-64 host with ARM64 binfmt emulation.
Point `NIXPKGS` at a Nixpkgs source directory. The test builds a NixOS
firmware tree and unpacks the initrd to compare the early files.

```sh
nix build --no-link --print-out-paths --option extra-platforms aarch64-linux \
  -I nixpkgs="$NIXPKGS" --file projects/nix/test/asus_zenbook_a14_ux3407na.nix
```

When updating the ASUS package, compare the 14 files with
[GrapheneBook's verified firmware](../graphenebook/README.md#extract-asus-zenbook-a14-firmware).
The module was tested with NixOS 26.11 and Linux 7.4 under emulation.
Physical hardware support remains unverified.
