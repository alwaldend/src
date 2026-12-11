## 1. Bazel integration

- [x] 1.1 Pin `rules_nixpkgs_core` and verify the resolved version with Bzlmod.
- [x] 1.2 Document the configuration and verify the Bazel label with a representative image output directory.

Bazel 9.3.1 resolved `rules_nixpkgs_core` 0.14.2. A local fixture exercised
the patched extension and checked the bytes behind `@example_nixos_image//:iso`
for two revisions of the declared configuration. The fixture substituted a
local command for Nix. Building a bootable image still requires a Nix runner.
