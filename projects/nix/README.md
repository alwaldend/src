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

The flake locks Nixpkgs to a specific NixOS 26.11 release. The laptop
module, live ISO, checks and BIOS package use that same input.

- Export reusable NixOS modules as `nixosModules.<name>`.
- Expose standalone images as `packages.<system>.<name>`, where
  `<system>` identifies the machine that builds the image.

Check the flake from the repository root with Nix and flakes enabled.
The first run may need to download the locked inputs.

```sh
export NIX_PATH=
flake="path:$PWD/projects/nix"
nix flake check --no-update-lock-file --all-systems --no-build "$flake"
nix eval --no-update-lock-file --json "$flake#nixosModules" --apply builtins.attrNames
nix eval --no-update-lock-file --json "$flake#packages" --apply builtins.attrNames
```

The `repo-nix` skill covers component placement, image builds and
verification on hosts with a per-user Nix store.

## Alwaldend CA

Add `inputs.shared.nixosModules.alwaldend_ca` to a NixOS system's
`modules` list when this flake is available as `inputs.shared`.
The module adds the Alwaldend server CA chain, including the root,
to the standard system trust store. The Zenbook live image imports
it separately from the hardware module.

The [public server CA snapshot](../../data/ssl/alwaldend.com/README.md#server-certificate-ca)
is outside the flake. After a rotation, refresh the copy and check it
from the repository root.

```sh
bazel run //projects/nix/modules/alwaldend_ca:update
bazel test //projects/nix/modules/alwaldend_ca:update_test
```

On x86-64 Linux with ARM64 emulation, verify the live system's CA bundle.

```sh
NIX_PATH= nix build --no-update-lock-file --no-link \
  --option extra-platforms aarch64-linux \
  "path:$PWD/projects/nix#checks.x86_64-linux.alwaldend_ca"
```

## ASUS Zenbook A14 UX3407NA

Import the module in an ARM64 NixOS configuration. For example, when
the flake above is available as `inputs.shared`, add this entry to
the system's `modules` list.

```nix
inputs.shared.nixosModules.asus_zenbook_a14_ux3407na
```

The module selects Linux 7.4 and its
`qcom/glymur-asus-zenbook-a14-ux3407na.dtb` device tree. It makes the
clock, USB, PCIe, NVMe, keyboard, touchpad and Wi-Fi drivers available
during early boot. USB discovery needs both the PHY drivers and the
NXP PTN3222 and Qualcomm SMB2370 repeaters referenced by the device tree.

The module enables systemd-boot. Mount the EFI system partition at
`/boot` or set `boot.loader.efi.efiSysMountPoint` to its mount point.
NixOS installs the ARM64 loader and writes a boot entry for the kernel,
initrd and Zenbook device tree. The consuming system defines its
filesystems and controls whether NixOS can modify EFI variables.

### Boot a live console from USB

The **UX3407NA** ISO starts a local root shell. It keeps changes in RAM
and reads the compressed Nix store from USB. Leave the drive connected
until shutdown. Booting the image leaves the internal SSD unmounted.

UEFI reads systemd-boot from the USB drive's EFI partition. The loader
starts a unified kernel image (UKI) containing Linux, the initrd, the
kernel command line and the UX3407NA device tree blob (DTB). The initrd
finds the same drive by its `NIXOS_A14` label. Linux drivers load
[device firmware](#firmware) without updating UEFI.

![Zenbook UEFI starts systemd-boot and the unified kernel image. The initrd combines the read-only USB store with a writable layer in RAM for the live console.](assets/zenbook-live-boot.svg)

Build on ARM64 Linux or on x86-64 Linux with ARM64 binfmt emulation.
From the repository root, run

```sh
mkdir -p out
export NIX_PATH=
flake="path:$PWD/projects/nix"
image=asus_zenbook_a14_ux3407na_iso
result=$(nix build --no-update-lock-file --option extra-platforms aarch64-linux \
  --no-link --print-out-paths "$flake#$image") &&
  nix store cat "$result/iso/zenbook.iso" > out/zenbook.iso
```

On x86-64 Linux, verify the boot partition and live store with

```sh
nix build --no-update-lock-file --option extra-platforms aarch64-linux \
  --no-link "$flake#checks.x86_64-linux.$image"
```

Write the ISO as a disk image to a spare USB drive. This erases the drive.
Select the USB drive in the Zenbook's UEFI boot menu. The firmware must
allow unsigned EFI programs. The live system skips the wait for TPM devices.

At the console, check the board, boot loader, disks and Wi-Fi.

```sh
cat /proc/device-tree/model && echo
bootctl status
lsblk -o NAME,MODEL,TRAN,MOUNTPOINTS
nmcli device wifi list
```

Look for systemd-boot under **Current Boot Loader**. A warning about
the missing EFI partition is expected because the live system leaves
that partition unmounted.

The live image allows the Qualcomm display driver to take over from
UEFI without a boot menu edit. Its device tree limits the internal
panel to 2.7 Gbit/s per lane, following the [UX3407NA project's eDP
workaround](https://github.com/chrispouliot/linux-zenbook-a14-arm/blob/main/patches/a14-edp-hbr.dtsi).
External displays keep the kernel's link rates.

The image keeps unused clocks, power domains and regulators on, which
can increase power consumption. Run `poweroff` when finished.

### Firmware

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
The module leaves the laptop's UEFI unchanged.

### Update the UX3407NA BIOS from USB

The direct USB update from BIOS 310 to 316 worked on the **UX3407NA**.
Check the full model before proceeding. Other Zenbook A14 models use
different firmware.

The [ASUS download page](https://www.asus.com/supportonly/ux3407na/helpdesk_download/)
lists BIOS 316 in the Qualcomm Board Support Package V1.316.4500.0.
Nix verifies the package, extracts `BIOS/Cabfile/UX3407NA.316` without
running the installer and checks the capsule's SHA-256.

From the repository root on x86-64 or ARM64 Linux, build the capsule and
export it under its original filename. This also works with a rootless
Nix store.

```sh
mkdir -p out
bios=$(NIX_PATH= nix build --no-update-lock-file --no-link --print-out-paths \
  "path:$PWD/projects/nix#asus_zenbook_a14_ux3407na_bios") &&
  nix store cat "$bios" > out/UX3407NA.316
```

Copy the file to the root of a FAT32 USB volume. Set `usb` to its mount
point. Continue only if the comparison succeeds.

```sh
usb=/path/to/mounted/usb
mountpoint -q "$usb" &&
  cp -i out/UX3407NA.316 "$usb/" &&
  cmp out/UX3407NA.316 "$usb/UX3407NA.316"
```

1. Eject the drive and connect it to the Zenbook. Connect AC power and
   charge the battery above 20%. If Windows uses BitLocker, have the
   recovery key available.
2. Hold **F2** while powering on. In UEFI, open the
   [firmware update utility](https://www.asus.com/support/faq/1008859/)
   and select `UX3407NA.316` on the USB drive.
3. Confirm the model and version before starting. Keep power connected
   through all restarts. Reopen UEFI and check that **Main** shows
   version **316**.

ASUS also documents the [Windows update procedure for ARM devices](https://www.asus.com/support/faq/1008276/).
That procedure installs the full board support package, including drivers.

### Verify the boot files

Use an ARM64 builder or an x86-64 host with ARM64 binfmt emulation.
The check verifies the ARM64 systemd-boot binary and compares the
boot entry's device tree with the kernel's copy. It also resolves
drivers in the unpacked initrd and compares early firmware with the
installed files.

```sh
NIX_PATH= nix build --no-update-lock-file --no-link --print-out-paths \
  --option extra-platforms aarch64-linux \
  "path:$PWD/projects/nix#checks.aarch64-linux.asus_zenbook_a14_ux3407na"
```

When updating the ASUS package, compare the 14 files with
[GrapheneBook's verified firmware](../graphenebook/README.md#extract-asus-zenbook-a14-firmware).
The UX3407NA reached the initrd console with working display, keyboard
and NVMe. If startup times out waiting for `NIXOS_A14`, press Enter
and run `lsblk -o NAME,SIZE,TRAN,LABEL` and `ls /sys/bus/usb/devices`.
An empty USB device list means Linux has yet to enumerate a USB bus.
