{ pkgs }:
let
  asus = import ./bsp.nix pkgs;
in
{
  boot.kernelPackages = pkgs.linuxKernel.packages.linux_7_4;
  boot.loader.systemd-boot.enable = true;
  hardware.deviceTree.name = "qcom/glymur-asus-zenbook-a14-ux3407na.dtb";

  boot.initrd.availableKernelModules = [
    "tcsrcc-glymur"
    "phy-qcom-qmp-usb"
    "phy-qcom-m31-eusb2"
    # The M31 PHYs reference these repeaters through the device tree.
    "phy-nxp-ptn3222"
    "phy-qcom-eusb2-repeater"
    "phy-qcom-qmp-combo"
    "phy-qcom-qmp-pcie-multiphy"
    "nvme"
    "i2c-qcom-geni"
    "i2c-hid-of"
    "gpi"
    "hid-generic"
    "usbhid"
    "ath12k_wifi7"
  ];

  # Prefer the board's Bluetooth calibration where Linux firmware overlaps.
  hardware.firmware = [
    (pkgs.lib.hiPrio asus.firmware)
    pkgs.linux-firmware
  ];

  # NixOS resolves compressed variants of these firmware paths.
  boot.initrd.extraFirmwarePaths = asus.firmware.paths ++ [
    "ath12k/QCC2072/hw1.0/board-2.bin"
    "ath12k/QCC2072/hw1.0/firmware-2.bin"
  ];
}
