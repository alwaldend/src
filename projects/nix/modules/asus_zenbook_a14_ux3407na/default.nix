{ lib, pkgs, ... }:
let
  asus = pkgs.callPackage ./firmware.nix { };
in
{
  # Prefer the board's Bluetooth calibration where Linux firmware overlaps.
  hardware.firmware = [
    (lib.hiPrio asus)
    pkgs.linux-firmware
  ];

  # NixOS resolves compressed variants of these firmware paths.
  boot.initrd.extraFirmwarePaths = asus.paths ++ [
    "ath12k/QCC2072/hw1.0/board-2.bin"
    "ath12k/QCC2072/hw1.0/firmware-2.bin"
  ];
}
