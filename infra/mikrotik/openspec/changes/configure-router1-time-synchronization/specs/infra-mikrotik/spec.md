## ADDED Requirements

### Requirement: Synchronize Router1 and provide LAN time

A scoped Terraform root SHALL configure Router1 to synchronize with external NTP sources and serve synchronized time to existing LAN clients. The server SHALL NOT advertise its unsynchronized local clock as valid time.

#### Scenario: Verify Router1 after applying the NTP configuration

- **WHEN** Router1 acquires a valid upstream NTP source
- **THEN** Router1 serves usable NTP replies over the existing wired LAN access
- **AND** the Terraform root owns only Router1 NTP resources
