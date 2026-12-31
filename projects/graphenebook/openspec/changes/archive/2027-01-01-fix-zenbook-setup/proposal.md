## Why

Pressing Next on Location services sends the desktop user through a
biometric activity with no available sensors and returns to Location.
The laptop also reset. Two taps in QEMU reproduced the loop with the
same running system server and wizard.

## What Changes

Route the sensorless desktop to Android's existing screen-lock picker.
Keep Back distinct from confirming a skip and let the first desktop
administrator complete setup. Skip the hardware ripple that crashes
SystemUI on the software display. Test setup through the launcher on
the booted image.

## Capabilities

### Modified Capabilities

- `android-image` covers the desktop first-run path.

## Impact

The pinned Android source overlay, USB boot check and instructions change.
