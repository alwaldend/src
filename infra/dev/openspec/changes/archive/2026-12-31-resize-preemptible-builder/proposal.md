## Why

Yandex rejected the initial rental on quota grounds. Operators need to
select a supported size and zone before starting a build.

## What Changes

- Default an enabled rental to 96 AMD Zen 4 vCPUs, 192 GiB RAM and a 900 GiB network SSD in ru-central1-d.
- Accept an explicit resource configuration for other quotas. Keep rentals disabled by default.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `preemptible-build-vm` allows sizing the opt-in builder.

## Impact

Only the temporary dev builder changes. Moving the subnet between zones
requires replacement. Resizing an existing rental can interrupt a build.
