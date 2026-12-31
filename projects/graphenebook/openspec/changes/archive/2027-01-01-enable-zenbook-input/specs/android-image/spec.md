## ADDED Requirements

### Requirement: Zenbook desktop display and input

The experimental desktop USB image SHALL keep console writes off the
Android display after handoff and include the drivers for both built-in
HID-over-I²C devices.

#### Scenario: Android owns the firmware display

- **WHEN** Android presents Setup Wizard on the Zenbook panel
- **THEN** the Linux console uses the virtual framebuffer and the EFI boot console has retired

#### Scenario: Built-in input devices

- **WHEN** Linux probes the keyboard and touchpad from the board device tree
- **THEN** the kernel includes the Qualcomm GENI I²C controller, GPI DMA, HID-over-I²C and input event drivers without loading modules
