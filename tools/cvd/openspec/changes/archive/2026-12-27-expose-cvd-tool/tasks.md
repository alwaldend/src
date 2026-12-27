## 1. Share the CLI

- [x] 1.1 Confirm the tools command fails before the package exists.
- [x] 1.2 Add the alias and verify version and help through both entry points.

## Verification

The GrapheneBook CLI test failed when the new tools label was missing.
It passed after the alias was added. Both labels resolved to the same
executable, reported the pinned version and listed `create` in help.
