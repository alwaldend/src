{ config, lib, modulesPath, pkgs, ... }:
{
  imports = [
    "${modulesPath}/profiles/minimal.nix"
    "${modulesPath}/installer/cd-dvd/iso-image.nix"
  ];

  # The ISO module includes GRUB even when the image boots with systemd-boot.
  options.environment.systemPackages = lib.mkOption { apply = lib.remove pkgs.grub2; };
  options.system.extraDependencies = lib.mkOption { apply = lib.remove pkgs.grub2_efi; };

  config = {
    system.stateVersion = "26.11";
    system.nixos.versionSuffix = lib.fileContents "${pkgs.path}/.version-suffix";
    isoImage.volumeID = "NIXOS_A14";
    isoImage.squashfsCompression = "zstd -Xcompression-level 6";
    services.getty.autologinUser = "root";
    networking.networkmanager.enable = true;

    # Limit link training to HBR on the internal panel only.
    hardware.deviceTree.dtbSource =
      let
        inherit (config.hardware.deviceTree) kernelPackage name;
      in
      pkgs.runCommand "zenbook-edp-hbr" { nativeBuildInputs = [ pkgs.dtc ]; } ''
        dtb="$out/${name}"
        install -Dm644 ${kernelPackage}/dtbs/${name} "$dtb"
        edp=$(fdtget "$dtb" /__symbols__ mdss_dp3_out)
        # Each frequency is a 64-bit value stored as two cells.
        fdtput -t u "$dtb" "$edp" link-frequencies 0 1620000000 0 2700000000
      '';

    # The live system has no writable EFI partition mounted at /boot.
    systemd.services.systemd-boot-random-seed.enable = false;

    boot.kernelParams = [
      # Keep clocks and power supplies active during device initialization.
      "clk_ignore_unused"
      "pd_ignore_unused"
      "regulator_ignore_unused"
      "console=tty0"
      "systemd.gpt_auto=0"
      # UEFI reports a TPM that the pinned kernel cannot expose.
      "systemd.tpm2_wait=0"
    ];
  };
}
