## 1. Build live media

- [x] 1.1 Cover the removable boot path and live payload with an image check.
- [x] 1.2 Export a console ISO that imports the Zenbook module.

## 2. Verify the result

- [x] 2.1 Inspect the ISO, test the boot path in ARM64 emulation and document physical testing.
- [x] 2.2 Validate the flake, specifications and repository checks.

The flake check first failed on the missing package. The built ISO's
GPT and El Torito entries expose the EFI partition. The loader, kernel,
initrd, UX3407NA device tree and SquashFS match their Nix inputs.
Rebuilding the UKI, SquashFS and ISO offline reproduced the same bytes.
Native ukify with the NixOS configuration avoided an emulated Python
import failure.

ARM64 QEMU booted the USB image with its virtual device tree substituted
and reached the local root prompt on tty1. A serial console run confirmed
systemd-boot, systemd-stub, Linux 7.4, a tmpfs root and a read-only ISO.
The first run failed to update the EFI random seed without a mounted
EFI partition. Disabling that write for live media left zero failed units.

## 3. USB discovery on the laptop

The physical boot reached the emergency console. The display, keyboard
and NVMe worked, but Linux enumerated no USB devices. The initial ramdisk
timed out waiting for the live drive and both TPM devices.

- [x] 3.1 Test the early USB repeater drivers and include both in the laptop module.
- [x] 3.2 Skip the TPM wait on live media and verify the rebuilt USB image.

The old image failed the new driver and command line checks. Both
passed after rebuilding. Extracting the new UKI confirmed that its
initrd carries both repeater modules. The physical USB path still
needs a retest on the laptop.
