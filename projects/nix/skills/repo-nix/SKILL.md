---
name: repo-nix
description: >-
  Place, build and verify Nix flakes, reusable modules and NixOS images
  in this repository. Use for rootless Nix builds and Bazel integration.
---

# Work with Nix

## Choose the owner

- Keep reusable components and miscellaneous images in `projects/nix`.
  Read its README for the flake outputs. A standalone recovery ISO
  belongs here even if a particular team uses it.
- Put images tailored to the repository's infrastructure in
  `infra/images/defs/<image>`. Follow `infra/images/README.md` and
  `repo-infra`. Keep deployment settings with that image and import
  shared modules from the project. Check that the consumer's flake
  can resolve the module from its declared inputs in a clean checkout.
- For Nix installation on dev1, follow `infra/dev/ansible/README.md`.
  Check `nix --version` and `nix-build --version` before diagnosing a
  missing CLI. Installing packages and rebooting are separate operations.

## Make builds reproducible

Inspect the owning flake and its callers. Declare sources, verified
downloads and transformations such as firmware extraction in Nix.
Reuse approved inputs. Follow `repo-external-dependency` for new inputs
and pin changes.

Pin Nixpkgs to an exact release or revision. Generate `flake.lock` with
Nix, review it and commit it. Hardcode the target architecture, kernel
series and board device tree for hardware-specific builds. Use a
versioned kernel package instead of `linuxPackages_latest`. Resolve the
kernel, device tree, firmware and tests from the same locked inputs.
Avoid host channels, `<nixpkgs>` and implicit caller package sets.
Verify with `NIX_PATH=` and `--no-update-lock-file`.

If a Bazel consumer needs the image, use the existing
`rules_nixpkgs_core` flake package extension. Declare the flake, its
lock when present, and imported files. Use the same output as the
direct Nix build. Keep Bazel-generated files out of the flake's inputs.
An independent Bazel target can supply expected files for a test.

## Verify the selected output

From the repository root, set `flake` to the owning directory. Use
`path:` for a working tree that includes new files. Confirm the same
inputs are tracked before delivery.

```sh
export NIX_PATH=
flake="path:$PWD/projects/nix"
nix flake check --all-systems --no-build --no-update-lock-file "$flake"
nix flake show --no-update-lock-file "$flake"
```

Empty sets may be hidden by `flake show`. Inspect them with `nix eval`
as in the project README. For an image, set `output` to the actual
flake reference including its attribute, and use the owning project's
platform options. Check emulation when the build executes target
binaries on a different architecture.

```sh
result=$(nix build --no-update-lock-file --no-link --print-out-paths "$output")
nix store ls "$result"
```

On a rootless host, a store path printed by Nix may be invisible to
other processes. Use `nix store cat` to export a regular file. For a
Bazel test, enter a shell with the image itself as the input. Nix
builds the image before entering the shell, avoiding a cold build
inside a namespace that may forbid nested builds.

```sh
nix shell --no-update-lock-file "$output"
# Inside the shell, set target to the consuming Bazel test label.
bazel --batch test "$target"
```

Batch mode keeps Bazel in the shell's mount namespace. Re-enter the
shell after changing the inputs. Verify the actual image contents,
including the boot architecture, required drivers and firmware.
Distinguish a virtual boot from a test on the target hardware.
Building or inspecting an image never requires writing a device.
