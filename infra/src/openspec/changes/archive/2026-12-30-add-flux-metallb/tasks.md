## 1. Vendor MetalLB

- [x] 1.1 Pin and project the verified native manifest and license.
- [x] 1.2 Check the updater, freshness, local base and consumers.

## Verification

Both source files match the v0.16.2 archive byte for byte. The generated module includes the fragment, dependency resolution left the lockfile unchanged and rerunning the updater produced identical files. Both freshness tests and the consuming render test passed.
