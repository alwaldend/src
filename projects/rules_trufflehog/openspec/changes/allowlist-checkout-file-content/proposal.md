## Why

A structured data file can contain a reviewed false positive while its format
has no comment syntax. A checkout approval tied to the checkout commit expires
even when later commits leave that file unchanged.

## What Changes

- Support exact checkout approvals keyed by detector, path, line, and the
  SHA-256 digest of the complete file.

## Impact

The tracked-checkout-scan capability gains an optional policy coordinate.
Existing commit-based entries continue to work in both scan modes.
