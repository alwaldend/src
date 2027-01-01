{ pkgs, iso }:
pkgs.runCommand "check-zenbook-live-iso" {
  nativeBuildInputs = [ pkgs.xorriso pkgs.mtools pkgs._7zz pkgs.squashfs-tools ];
} ''
  set -euo pipefail
  image=${iso}/iso/zenbook.iso
  xorriso -indev "$image" -report_system_area plain -report_el_torito plain > layout
  grep -i 'GPT type GUID.*28732ac11ff8d211ba4b00a0c93ec93b' layout
  grep 'El Torito boot img.*UEFI' layout
  xorriso -osirrox on -indev "$image" -extract /boot/efi.img esp -extract /nix-store.squashfs store
  mtype -i esp ::/EFI/BOOT/BOOTAA64.EFI | cmp - ${iso.loader}
  mcopy -i esp ::/EFI/Linux/nixos.efi live.efi
  7zz x -so -tPE live.efi .linux | cmp - ${iso.systemClosure}/kernel
  7zz x -so -tPE live.efi .initrd | cmp - ${iso.systemClosure}/initrd
  7zz x -so -tPE live.efi .dtb | cmp - ${iso.deviceTree}
  7zz x -so -tPE live.efi .cmdline > cmdline
  grep -F 'init=${iso.systemClosure}/init ' cmdline
  grep -wF 'systemd.tpm2_wait=0' cmdline
  cmp store ${iso.store}
  unsquashfs -cat store nix-path-registration > registration
  grep -Fx '${iso.systemClosure}' registration
  if grep -E '^/nix/store/[a-z0-9]+-grub-[0-9]' registration; then
    echo "The systemd-boot image includes GRUB" >&2
    exit 1
  fi
  cp layout "$out"
''
