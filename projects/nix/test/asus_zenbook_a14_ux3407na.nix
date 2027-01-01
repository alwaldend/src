# Test the exported module with the consumer's Nixpkgs.
let
  project = builtins.getFlake "path:${toString ../.}";
  system = import <nixpkgs/nixos/lib/eval-config.nix> {
    system = "aarch64-linux";
    modules = [
      project.nixosModules.asus_zenbook_a14_ux3407na
      ({ pkgs, ... }: {
        boot.kernelPackages = pkgs.linuxPackages_latest;
        boot.initrd.compressor = "zstd";
        boot.initrd.extraFirmwarePaths = [ "consumer.bin" ];
        hardware.enableRedistributableFirmware = false;
        hardware.firmware = [ (pkgs.writeTextDir "lib/firmware/consumer.bin" "keep me") ];
        hardware.firmwareCompression = "zstd";
        system.stateVersion = "26.11";
      })
    ];
  };
  inherit (system) config pkgs;
  board = "qcom/glymur/ASUSTeK/UX3407NA";
in
pkgs.runCommand "test-ux3407na-firmware" {
  nativeBuildInputs = [ pkgs.cpio pkgs.zstd ];
} ''
  set -euo pipefail
  runtime=${config.hardware.firmware}/lib/firmware
  initrd=${config.system.build.initialRamdisk}/initrd
  zstd -dc "$initrd" | cpio -id --quiet --no-absolute-filenames '*/lib/firmware/*'
  early=.${config.system.build.modulesClosure}/lib/firmware

  for file in consumer.bin.zst \
    ${board}/{qcadsp8480.mbn,adsp_dtbs.elf,qccdsp8480.mbn,cdsp_dtbs.elf,qcvss8480.mbn} \
    qca/{hmtbtfw20.tlv,hmtnv20.{bin,b105,b107,b108,b10f,b112,b3b}} \
    ath12k/QCC2072/hw1.0/{board.bin,board-2.bin.zst,firmware-2.bin.zst}; do
    test -s "$runtime/$file" || { echo "Missing $file"; exit 1; }
    cmp "$runtime/$file" "$early/$file"
  done
  test -s "$runtime/${board}/GLYMUR-ASUS-Zenbook-A14-UX3407NA-tplg.bin.zst"
  test -s "$runtime/qcom/glymur/gen80100_zap.mbn.zst"
  test -s "$runtime/qcom/glymur/usb4.bin.zst"
  mkdir "$out"
  ln -s "$runtime" "$out/firmware"
  ln -s "$initrd" "$out/initrd"
''
