## 1. PC disk

- [x] 1.1 Test the slot UUIDs, configuration limits and signed payloads.
- [x] 1.2 Assemble the PC disk with shared settings and per-slot boot images.

## 2. Validation

- [x] 2.1 Verify the disk, boot it on Q35 and check the existing image targets.
- [x] 2.2 Document the launch command and remaining boot limitation.

## Evidence

- Checked both development signatures, AVB metadata and kernel payloads.
  Both command lines contain 1,508 bytes. Their boot partition UUIDs
  match the respective on-disk GPT entries.
- Used the pinned desktop artifacts from the existing Soong build for
  image tests. The ordinary, serial, EFI and companion tests passed.
  The ordinary disk matched the saved build byte for byte.
- Booted the new single NVMe disk with the headless Q35 launcher under
  KVM. Slot A found the boot device via partition UUID, mounted
  `/system` successfully and started second-stage init. The subsequent
  wake alarm failure remains reproducible without the ACPI handoff.
