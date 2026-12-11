---
title: Third party
description: Third party tree
weight: 7
cascade:
  - categories:
      - third_party
---

This tree contains vendored and externally sourced code. All tracked content
follows the repository's public-source policy and retains its upstream license
and provenance requirements.

## Requirements

- Bazel targets MUST use repository-internal visibility unless an owning
  toolchain contract requires otherwise.
- Third-party content MUST NOT be represented or published as first-party
  source or artifacts.
- Third-party content MAY be used in builds.
- An explicit repackaging or mirroring target MAY publish an upstream artifact
  under its owner and license policy.

## NixOS images

Use the [Nixpkgs Bazel extension](https://github.com/tweag/rules_nixpkgs) to
expose an image from a checked-in NixOS flake. For an ISO, include a NixOS
installer ISO module and expose the resulting `config.system.build.isoImage`
derivation as `packages.<system>.nixos-image` in `flake.nix`. Keep `flake.lock`
beside `flake.nix` and declare the local source files the flake reads so Bazel
can detect changes to them.

For example, declare the image repository in `infra/example/include.MODULE.bazel`:

```starlark
rules_nixpkgs = use_extension(
    "@rules_nixpkgs_core//extensions:rules_nixpkgs.bzl",
    "rules_nixpkgs",
)
rules_nixpkgs.flake_package(
    name = "example_nixos_image",
    build_file_content = """
filegroup(
    name = "iso",
    srcs = glob(["iso/*.iso"], allow_empty = False),
    visibility = ["//visibility:public"],
)
""",
    nix_flake_file = "//infra/example:flake.nix",
    nix_flake_file_deps = ["//infra/example:configuration.nix"],
    nix_flake_lock_file = "//infra/example:flake.lock",
    nixopts = ["--no-update-lock-file"],
    package = "nixos-image",
)
use_repo(rules_nixpkgs, "example_nixos_image")
```

Regenerate the root module after adding the include. A machine that fetches
the image repository needs `nix` and `nix-build` on `PATH` and a Nix builder
that supports the image's system. Bazel invokes Nix during repository fetch.
Nix uses its store and configured substituters, and the Bazel target exposes
the ISO file from the resulting output directory.

```sh
bazel run //tools/bazel_module:update
bazel build @example_nixos_image//:iso
bazel cquery --output=files @example_nixos_image//:iso
```

## Blender assets

- [Pipkin Pippa mesh and diffuse texture](ai_darlin_pippa/README.md)
- [Human base meshes and demo scenes](org_blender_demo_assets/README.md)
- [Snow character rig](org_blender_studio_snow/README.md)
- [CMU breakdance clips](com_github_shriinivas_cmubvh/README.md)
- [Mixamo dance clips from the Pippa album](co_huggingface_tanish434_mixamo/README.md)
- [Kenney furniture](nl_kenney_furniture_kit/README.md)

Build an individual target to fetch its asset. The example below locates
the downloaded file under `external/` in the Bazel output base.

```sh
bazel build //third_party/com_github_shriinivas_cmubvh:helicopter
bazel info output_base
bazel cquery --output=files //third_party/com_github_shriinivas_cmubvh:helicopter
```

## Publish vendored helm

This is a state-changing operator example. An agent needs explicit publication
authority and must invoke the target through `bazel`.

```sh
bazel run //third_party:publish_helm.io_goharbor_helm_harbor
```

## Mirror release artifacts

```sh
bazel run //third_party/io_fluxcd_flux:pull
bazel run //third_party/io_fluxcd_flux:push
bazel run //third_party/io_controlplane_flux_operator:pull
bazel run //third_party/io_controlplane_flux_operator:push
```

Each pair uses `out/artifact-mirror` by default. Pass
`-- --directory /absolute/path` to use another staging directory.
The [artifact mirror tool](../tools/artifact_mirror/README.md) handles transfers.
Each package pulls and pushes only its own chart and images. Push uses the
third-party Forgejo publication configuration and the `src_third_party` AppRole.
It uploads the archives to the [Forgejo Helm repository](https://forgejo.alwaldend.com/api/packages/alwaldend/helm)
and the images to `forgejo.alwaldend.com/alwaldend/<image>:<tag>`.

The [Flux](io_fluxcd_flux/artifacts.json) and
[Flux Operator](io_controlplane_flux_operator/artifacts.json)
inventories own the upstream pins.
When installing a mirrored chart, set its image repositories to the
corresponding Forgejo OCI paths.
