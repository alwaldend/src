## Context

The pinned GBL is an EFI binary. Linux on Q35 cannot see OVMF's ACPI
root pointer after the handoff. A kernel command-line address did not
restore ACPI. A temporary legacy BIOS data area pointer did restore the
RTC and allowed GrapheneOS to create the wake alarm.

## Goals / Non-Goals

Boot the desktop on Q35 from one disposable NVMe image. Preserve the
ordinary UEFI probe, Fastboot and the existing two-disk profile.
Leave physical laptops, updates and production signing for later.

## Decisions

Use a small EFI application on the PC ESP to locate and validate the
firmware ACPI root pointer. Reserve low memory through boot services
and expose a copy via the extended BIOS data area before starting GBL
on the same volume. This avoids host access to guest RAM, guessed table
addresses and changes to Android's alarm policy. Use the existing
pinned EFI headers, compiler and linker. Keep the two-disk ESP unchanged.

Combine the PC firmware, NVMe and USB devices with the working QEMU
profile's graphics libraries and guest service channels. Keep the generic
PC probe independent of the Android build.

## Risks / Trade-offs

The legacy handoff depends on low memory being available in OVMF.
Exercise the actual firmware and preserve the original bootloader bytes.
A VM exit code cannot prove boot completion. Check Android's property,
confirm the launcher and power down the guest through the serial console.
