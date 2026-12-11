---
title: Rules Packer
description: Bazel rules for Packer commands and local plugins
---

`packer_binary` and `packer_test` run a caller-selected Packer CLI with
Bazel-declared templates, supporting data, and plugin executables. Use the
repository's pinned Packer, XenServer, and Yandex Cloud targets on Linux x86-64
or ARM64.

```starlark
load("//tools/rules_packer/packer:defs.bzl", "packer_binary_map", "packer_test_map")

packer_binary_map(
    name = "image",
    srcs = glob(["*.pkr.hcl"]),
    data = ["provision.sh"],
    packer = "//third_party/com_hashicorp_packer:packer",
    plugins = ["//third_party/com_github_vatesfr_packer_plugin_xenserver:plugin"],
)

packer_test_map(
    name = "image_tests",
    srcs = glob(["*.pkr.hcl"]),
    data = ["provision.sh"],
    packer = "//third_party/com_hashicorp_packer:packer",
    plugins = ["//third_party/com_github_vatesfr_packer_plugin_xenserver:plugin"],
    validate = True,
)
```

Run `bazel run :image.build -- -var-file=/absolute/path/to/vars.pkrvars.hcl`
from the image package. The binary map also provides `.fmt_check` and
`.validate`. The test map generates `:image_tests.fmt_test` and, with
`validate = True`, `:image_tests.validate_test`. Use full `//package:target`
labels from the repository root.

The rules stage copies of `srcs` and links to `data` under the invocation
workspace. Inputs retain their repository-relative paths. External repository
inputs are staged under `external/<canonical-repository>/`. `chdir` defaults
to the target package. The command maps pass `.` as the final template operand.
For raw rules, set `template` to append an operand after both `arguments` and
command-line arguments. Leave it empty for commands without a template.

Each plugin label supplies an executable and its source address. The address
and the binary's version must satisfy the template's `required_plugins`
declaration. The launcher installs declared binaries into an isolated plugin
directory using Packer's local installer. The launcher disables the update check and supplies
its own Packer configuration and cache. Builders and their inputs determine
any network access during a build.

An explicit `build` invocation outside `bazel test` reports and retains its
working directory, including relative outputs. With `bazel run` it lives under
`out/rules_packer/`. Other invocations use disposable directories. Treat linked
`data` as read-only and use absolute paths for caller-supplied files outside
Bazel's declared inputs.

Standalone consumers load `@rules_packer//packer:defs.bzl` and supply their
own `packer` and `plugins` labels.

## Declare plugin archives

Use `packer_plugins` from `@rules_packer//:extensions.bzl` in a consuming
Bazel module. Each `archive` tag specifies a name, plugin source address,
release version, platform, equivalent HTTPS release URLs, SHA-256 SRI checksum,
and the executable's path within the archive. Import the generated repository
with `use_repo` and pass its `:plugin` label to `plugins`. Each archive target
is compatible with its declared Linux platform. The extension selects one
version per source across the module graph and accepts separate archives for
`linux_amd64` and `linux_arm64`.

The repository's [XenServer declaration](../../third_party/com_github_vatesfr_packer_plugin_xenserver/include.MODULE.bazel)
and [Yandex Cloud declaration](../../third_party/com_github_hashicorp_packer_plugin_yandex/include.MODULE.bazel)
show the pin format. Each package's `:plugin` alias selects the matching
archive for the target platform. For a locally built plugin, use
`packer_plugin` from `@rules_packer//packer:plugins.bzl` to expose its binary
and source address.
