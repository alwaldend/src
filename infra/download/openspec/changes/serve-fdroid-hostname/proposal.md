## Why

F-Droid needs a stable service hostname backed by the download publication tree.

## What Changes

- Alias the F-Droid hostname to the download hostname in both DNS views.
- Route HTTPS requests for the new hostname to the F-Droid publication directory.

## Capabilities

### New Capabilities

- `fdroid-hosting`: Dedicated HTTPS hosting for published F-Droid files.

### Modified Capabilities

None.

## Impact

Download DNS and both download host configurations.
