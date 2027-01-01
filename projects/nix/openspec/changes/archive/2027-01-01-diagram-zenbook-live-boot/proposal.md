## Why

The Zenbook uses the same USB drive twice. UEFI loads the boot files, then
Linux needs its own drivers to find the live store. A diagram can show
both steps and where device firmware fits.

## What Changes

Add a Mermaid flowchart to the Nix project's live USB instructions.

## Capabilities

The existing live ISO behavior stays the same.

## Impact

Only the project documentation and its diagram build targets change.
