## Why

The UX3407NA BIOS update worked directly from USB. The repository pins
the ASUS download but does not expose its firmware update file.

## What Changes

Export the verified BIOS capsule and document the manual update.

## Capabilities

### Modified Capabilities

- `zenbook-firmware` provides the capsule separately from Linux firmware.

## Impact

Use the existing board support package. Keep the vendor binary out of Git.
