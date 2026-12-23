## Why

Pixel 9 Tensor G4 experiments need Google's Linux host SDK. Google distributes
the Python package separately from the beta compiler.

## What Changes

Pin the published SDK wrapper and let developers supply a verified
compiler archive from disk or a private HTTPS URL. Keep the compiler out of source control and the Android APK.
