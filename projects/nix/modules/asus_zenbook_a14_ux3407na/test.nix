{ nixpkgs, zenbook }:
let
  system = nixpkgs.lib.nixosSystem {
    system = "aarch64-linux";
    modules = [
      zenbook
      ({ pkgs, ... }: {
        boot.initrd.includeDefaultModules = false;
        boot.initrd.availableKernelModules = [ "uas" ];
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
  kernel = config.boot.kernelPackages.kernel;
  tree = config.hardware.deviceTree;
  board = "qcom/glymur/ASUSTeK/UX3407NA";
in
assert kernel.version == "7.4";
assert config.system.boot.loader.id == "systemd-boot";
assert tree.name == "qcom/glymur-asus-zenbook-a14-ux3407na.dtb";
pkgs.runCommand "test-ux3407na" {
  nativeBuildInputs = [ pkgs.cpio pkgs.kmod pkgs.zstd ];
} ''
  set -euo pipefail
  test -x ${config.system.build.installBootLoader}
  test -s ${config.systemd.package}/lib/systemd/boot/efi/systemd-bootaa64.efi
  dtb=${config.boot.bootspec.extensions."org.nixos.systemd-boot".devicetree}
  cmp "$dtb" ${kernel}/dtbs/${tree.name}
  runtime=${config.hardware.firmware}/lib/firmware
  initrd=${config.system.build.initialRamdisk}/initrd
  zstd -dc "$initrd" | cpio -id --quiet --no-absolute-filenames '*/lib/firmware/*' '*/lib/modules/*'
  early=.${config.system.build.modulesClosure}

  # Resolve both loadable drivers and those built into this kernel.
  for driver in tcsrcc-glymur phy-qcom-{qmp-usb,m31-eusb2,qmp-combo,qmp-pcie-multiphy} \
    phy-nxp-ptn3222 phy-qcom-eusb2-repeater \
    nvme i2c-qcom-geni i2c-hid-of gpi hid-generic usbhid ath12k_wifi7 uas; do
    modprobe -d "$early" -S ${kernel.modDirVersion} --show-depends "$driver"
  done

  for file in consumer.bin.zst \
    ${board}/{qcadsp8480.mbn,adsp_dtbs.elf,qccdsp8480.mbn,cdsp_dtbs.elf,qcvss8480.mbn} \
    qca/{hmtbtfw20.tlv,hmtnv20.{bin,b105,b107,b108,b10f,b112,b3b}} \
    ath12k/QCC2072/hw1.0/{board.bin,board-2.bin.zst,firmware-2.bin.zst}; do
    test -s "$runtime/$file" || { echo "Missing $file"; exit 1; }
    cmp "$runtime/$file" "$early/lib/firmware/$file"
  done
  test -s "$runtime/${board}/GLYMUR-ASUS-Zenbook-A14-UX3407NA-tplg.bin.zst"
  test -s "$runtime/qcom/glymur/gen80100_zap.mbn.zst"
  test -s "$runtime/qcom/glymur/usb4.bin.zst"
  mkdir "$out"
  ln -s "$dtb" "$out/zenbook.dtb"
  ln -s "$runtime" "$out/firmware"
  ln -s "$initrd" "$out/initrd"
''
