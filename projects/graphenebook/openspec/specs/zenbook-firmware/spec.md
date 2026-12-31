# zenbook-firmware Specification

## Purpose

GrapheneBook developers can obtain ASUS Zenbook A14 UX3407NA firmware on Linux from a pinned vendor package.

## Requirements

### Requirement: Standalone Zenbook firmware

GrapheneBook SHALL extract the UX3407NA board firmware on Linux x86-64
without running the Windows installer or fetching the Android checkout.

#### Scenario: Build the firmware directory

- **WHEN** a developer builds `:zenbook_firmware`
- **THEN** the output contains only the 13 required files and the video firmware at their Linux firmware paths
- **AND** the audio DSP files come from the driver directory selected by the ASUS INF
- **AND** the Wi-Fi board file is installed as `ath12k/QCC2072/hw1.0/board.bin`

#### Scenario: Detect a changed selection

- **WHEN** a selected firmware file is absent, placed at a different path or has different bytes
- **THEN** the build or the firmware test fails
