## ADDED Requirements

### Requirement: Single-disk PC boot configuration

GrapheneBook SHALL provide a PC disk with development-signed boot images
that identify their own GPT partitions and supply the desktop settings
without a companion disk.

#### Scenario: Mount the desktop on NVMe

- **WHEN** the developer boots `:pc_disk` in the headless Q35 profile
- **THEN** first-stage init selects the desktop fstab and finds the NVMe disk by partition UUID
- **AND** Android mounts `/system` and starts second-stage init

#### Scenario: Preserve the boot chain

- **WHEN** the PC disk is assembled
- **THEN** both boot slots carry the shared Android settings and serial console arguments with the UUID of their respective GPT entry
- **AND** the kernel, rollback index, build properties and other desktop image inputs stay unchanged
- **AND** the builder rejects settings that cannot fit in the Android boot header
