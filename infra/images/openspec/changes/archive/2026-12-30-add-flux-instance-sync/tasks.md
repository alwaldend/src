## 1. Share the pins

- [x] 1.1 Make the existing inventory available to the Flux bootstrap package and verify its offline check.
- [x] 1.2 Verify the inventory test against the operator overlay package.

## Verification

The bootstrap test found the selected release and both controllers in the
inventory. The embedded upstream-alpine image tags and digests matched the
inventory and public mirror for both controllers.

The operator inventory test passed with the new manifest label.
