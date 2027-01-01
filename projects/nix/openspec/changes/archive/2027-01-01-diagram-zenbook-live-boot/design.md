## Context

The ASUS package contains both a BIOS update and device firmware.

## Decisions

Show the installed UEFI as the entry point. Draw device firmware as an input
to Linux and leave the manual BIOS update in its own README section. Use a
vertical flow so the USB and RAM layers fit side by side at reading width.

## Risks

A boot diagram could imply that the laptop completed every stage. Describe
the configured path and keep hardware observations separate.
