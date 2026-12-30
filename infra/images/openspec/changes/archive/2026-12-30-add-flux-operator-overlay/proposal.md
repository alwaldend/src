## Why

The Flux mirror still covers 2.8.5. The vendored operator also includes Flux 2.10.2, and the new overlay needs a check against the operator image inventory.

## What Changes

Refresh the Flux CLI and seven controller image pins for 2.10.2. Test the separate operator overlay against its existing mirror pin.

## Impact

Keep the existing Images publisher and independent operator inventory. No cluster resources change.
