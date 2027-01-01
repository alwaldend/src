## Why

The UX3407NA console goes black during startup even though the live
shell accepts commands. The current ISO prevents the Qualcomm driver
from taking over the firmware display.

## What Changes

Allow kernel modesetting on a normal boot and test the command line
embedded in the ISO.

## Capabilities

### Modified Capabilities

- `zenbook-live-iso` permits native display initialization by default.

## Impact

Only the live image changes. The hardware module and boot loader stay
unchanged.
