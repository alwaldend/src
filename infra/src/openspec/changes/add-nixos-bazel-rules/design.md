## Context

The root workspace collects general Bazel Central Registry dependencies in
`third_party/include.MODULE.bazel`.

## Decisions

Use the upstream `flake_package` extension directly. It runs `nix build`
when Bazel fetches the image repository and exposes the output directory
through Bazel labels. Image owners supply the flake, its lock, and the image
attribute. The dependency pin adds no global Nix toolchain registration.

Pin `rules_nixpkgs_core` at version `0.14.2` from the Bazel Central Registry.
That version includes Bazel 9 compatibility fixes. For an ISO, select a
flake output backed by `config.system.build.isoImage`. Declare the imported
local modules as `nix_flake_file_deps` and pass `--no-update-lock-file` to
Nix. Export the resulting `iso/*.iso` file through a Bazel `filegroup`.

Version 0.14.2 passes label objects to a repository rule attribute that
requires strings when the extension declares local flake dependencies. A
one-line module patch activates the upstream macro's existing Bzlmod label
conversion. Remove the patch when the pinned release fixes that call.

## Validation

Resolve the exact pinned module and verify the extension's image label with a
representative directory output. A bootable image build requires a Nix runner
and an image owner's locked flake.
