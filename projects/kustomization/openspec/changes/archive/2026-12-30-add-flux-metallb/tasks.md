## 1. Share the native base

- [x] 1.1 Pin and render both Forgejo images in the reusable MetalLB package.

## Verification

All 26 native objects render offline. Only the two container image references change in the reusable overlay. The webhook Secret has no data and the privileged namespace matches the upstream base.
