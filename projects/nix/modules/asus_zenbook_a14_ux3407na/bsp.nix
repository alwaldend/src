pkgs:
let
  inherit (pkgs) lib;

  # Match the ASUS BSP pinned in third_party/com_asus_ux3407na.
  bsp = pkgs.fetchurl {
    name = "QualcommBSP.exe";
    url = "https://dlcdnets.asus.com/pub/ASUS/nb/Image/Driver/DriverPackage/53331/SOCPackage_forWebSite_Qualcomm_Z_V1.316.4500.0_53331.exe";
    hash = "sha256-/AJyOUy7Euy2U+8SMq3kKqzAuSzeaXiRzXv4cWR5CFI=";
  };

  board = "qcom/glymur/ASUSTeK/UX3407NA";
  files = {
    # The ASUS INF selects the top-level files. The ADSP/ copies differ.
    "QualcommBSP/Subsystem/qcsubsys_ext_adsp8480/qcadsp8480.mbn" = "${board}/qcadsp8480.mbn";
    "QualcommBSP/Subsystem/qcsubsys_ext_adsp8480/adsp_dtbs.elf" = "${board}/adsp_dtbs.elf";
    "QualcommBSP/NPU/qcnspmcdm8480/qccdsp8480.mbn" = "${board}/qccdsp8480.mbn";
    "QualcommBSP/NPU/qcnspmcdm8480/cdsp_dtbs.elf" = "${board}/cdsp_dtbs.elf";
    "QualcommBSP/GFX/qcdx8480/qcvss8480.mbn" = "${board}/qcvss8480.mbn";
    "QualcommBSP/WIFI_BT/qcwlancol8480/bdwlan_qcc2072_1p0_ncm820A.elf" = "ath12k/QCC2072/hw1.0/board.bin";
    "QualcommBSP/WIFI_BT/qcbluetooth8480/hmtbtfw20.tlv" = "qca/hmtbtfw20.tlv";
    "QualcommBSP/WIFI_BT/qcbluetooth8480/hmtnv20.bin" = "qca/hmtnv20.bin";
    "QualcommBSP/WIFI_BT/qcbluetooth8480/hmtnv20.b3b" = "qca/hmtnv20.b3b";
    "QualcommBSP/WIFI_BT/qcbluetooth8480/hmtnv20.b105" = "qca/hmtnv20.b105";
    "QualcommBSP/WIFI_BT/qcbluetooth8480/hmtnv20.b107" = "qca/hmtnv20.b107";
    "QualcommBSP/WIFI_BT/qcbluetooth8480/hmtnv20.b108" = "qca/hmtnv20.b108";
    "QualcommBSP/WIFI_BT/qcbluetooth8480/hmtnv20.b10f" = "qca/hmtnv20.b10f";
    "QualcommBSP/WIFI_BT/qcbluetooth8480/hmtnv20.b112" = "qca/hmtnv20.b112";
  };
  archivePaths = lib.escapeShellArgs (builtins.attrNames files);
in
{
  bios = pkgs.runCommand "UX3407NA.316" {
    nativeBuildInputs = [ pkgs._7zz ];
    outputHash = "sha256-JC/+kSMShMCu2ugJ6DqLgsAXR7yN8PH3PXEPnuOF75A=";
  } ''
    7zz x -so -spd ${bsp} "BIOS/Cabfile/$name" > "$out"
  '';

  firmware = pkgs.runCommand "ux3407na-firmware" {
    nativeBuildInputs = [ pkgs._7zz ];
    passthru = {
      compressFirmware = false;
      paths = builtins.attrValues files;
    };
  } ''
    7zz x -y -spd ${bsp} ${archivePaths}
    ${lib.concatStringsSep "\n" (lib.mapAttrsToList (src: dest: ''
      install -Dm644 "${src}" "$out/lib/firmware/${dest}"
    '') files)}
  '';
}
