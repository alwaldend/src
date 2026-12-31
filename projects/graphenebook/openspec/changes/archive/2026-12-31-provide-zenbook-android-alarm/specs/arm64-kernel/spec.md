## ADDED Requirements

### Requirement: Awake Android alarm on the Zenbook

The MiniDroid USB kernel SHALL support Android init's boot-time alarm
without taking ownership of the firmware alarm or relying on QEMU's RTC.

#### Scenario: Android starts without a hardware alarm

- **WHEN** the developer boots the ARM64 Android USB with no hardware RTC driver for QEMU's PL031
- **THEN** the kernel registers a software alarm source and Android reaches the service readiness marker

#### Scenario: Preserve the other kernel profiles

- **WHEN** the developer builds the generic or diagnostic kernel
- **THEN** the kernel does not include the software RTC test driver
