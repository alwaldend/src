## 1. Enable native modesetting

- [x] 1.1 Make the ISO check reject the current firmware-only command line and confirm it fails.
- [x] 1.2 Remove `nomodeset` from the live image and update the boot notes.
- [x] 1.3 Rebuild the ISO, verify its embedded command line and run the flake checks.

## Evidence

The ISO check failed on the previous embedded command line and passed
on the rebuilt image. The only boot option removed was `nomodeset`.
The loader and device tree matched the previous USB image. The locked
flake, hardware and CA checks passed. The internal panel still needs a
physical boot test.
