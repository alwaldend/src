## Why

Disabling an app in Android can leave its old row in the launcher. That row
offers an action Android can no longer perform.

## What Changes

- List packages that have an enabled launcher activity for the current Android user.
- Remove stale rows when Android reports that a package changed, and restore eligible rows after re-enabling.

## Capabilities

### New Capabilities

### Modified Capabilities

- `project-android-launcher` covers discovery and refresh of enabled apps.

## Impact

Android launcher discovery, activity lifecycle, and stored app list.
