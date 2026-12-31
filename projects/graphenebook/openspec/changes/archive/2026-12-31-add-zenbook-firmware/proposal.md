## Why

GrapheneBook needs the ASUS Zenbook A14 UX3407NA firmware before
testing Snapdragon X2 hardware. ASUS distributes the board files in
a Windows installer. A reproducible build can extract the files on
Linux without a Windows installation.

## What Changes

Pin the manufacturer's package and the Linux 7-Zip tool. Expose a
standalone firmware directory with the selected board files and test
the exact installed paths and bytes.

## Capabilities

### New Capabilities

- `zenbook-firmware` supplies the firmware files for the UX3407NA.

## Impact

The new manual target runs independently of the Android checkout and
the x86 images. No firmware is committed, installed or deployed.
