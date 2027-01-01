## 1. Limit the internal display link

- [x] 1.1 Confirm the ISO check rejects the uncapped device tree.
- [x] 1.2 Limit the link rate in the live device tree and document its scope.
- [x] 1.3 Build and inspect the ISO, compare the two device trees and run the flake checks.

## Evidence

The ISO check failed with the original four rates. The rebuilt image
passed the ISO, hardware and CA checks. The embedded device tree matched
the result of applying the HBR overlay with `fdtoverlay` byte for byte.
Comparing both decoded trees showed that only the internal endpoint
lost the 5.4 and 8.1 Gbit/s rates. The kernel, initrd and boot loader
were unchanged. The effect on the physical panel remains unverified.
