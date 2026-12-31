## Why

The dependency skill discourages direct Git repositories while leaving
module overrides unaddressed. Fetching an override during module resolution
can break builds that never use the source.

## What Changes

Recommend avoiding Git overrides. Explain how to keep source checkouts lazy
and add a regression case for an unavailable firmware remote.

## Impact

Only the external dependency skill and its evaluation guidance change.
