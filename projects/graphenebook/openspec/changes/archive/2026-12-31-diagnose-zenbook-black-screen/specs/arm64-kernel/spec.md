## ADDED Requirements

### Requirement: Diagnose loss of the Zenbook display

The Zenbook diagnostic image SHALL skip late shutdown of unused clocks
and power domains and signal completion even when the display goes dark.

#### Scenario: Preserve the firmware display resources during boot

- **WHEN** the Zenbook kernel reaches late initialization
- **THEN** it skips the unused clock and power domain shutdown passes

#### Scenario: Signal that USB diagnostics completed

- **WHEN** the diagnostic init finishes reporting results, including any errors
- **THEN** it announces a restart and requests a system reboot after 20 seconds
- **AND** if the request fails, it reports the error and keeps PID 1 alive

#### Scenario: Keep a kernel panic distinct from the timed restart

- **WHEN** the Zenbook diagnostic kernel panics
- **THEN** its panic handler does not automatically reboot the machine
