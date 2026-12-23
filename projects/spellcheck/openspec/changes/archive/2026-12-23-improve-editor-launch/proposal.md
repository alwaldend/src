## Why

The app uses a generic launcher icon and the title starts before the draft.
Focus alone has not consistently opened the keyboard on user devices.

## What Changes

Add an adaptive launcher icon, align the title with the draft and request
the keyboard explicitly once the window can accept input.

## Capabilities

### Modified Capabilities

- `android-launcher` clarifies launch behavior and title placement.

## Impact

Android resources, launcher UI and the smoke test change.
