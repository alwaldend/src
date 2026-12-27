---
title: Local tools
description: Reuse standalone developer binaries across Bazel worktrees
---

## Selection

Set `LOCAL_TOOL_DIR` in your user `~/.bazelrc` to the absolute path of
`~/.cache/alwaldend/tools`. For example, if your home directory is
`/home/dev`, add this line.

```text
common --repo_env=LOCAL_TOOL_DIR=/home/dev/.cache/alwaldend/tools
```

Populate the directory or refresh all registered binaries from a trusted checkout.

```sh
bazel run //tools/local_tools:cache
```

The command builds AL, its Vault provider, the certificate login helper,
the Forgejo, Harbor, PVE and Terraform backend plugins, and the Terraform
runner from source even when the cache is warm. The runner uses each
target's generated configuration, CLI and provider runfiles from Bazel.
Each file is replaced atomically. If a later copy fails,
earlier replacements remain in place. Rerun the command to finish the refresh.

Without a configured directory, Bazel builds from source. Each toolchain
checks only its declared filename. A missing, unreadable or non-executable
binary falls back to source independently. To list available host tools, run

```sh
bazel query 'filter("[.]host$", @local_tools//:all)'
```

Installed tools require the host OS and CPU on both the execution and
target platforms. CI and release use source. Clear the setting with
`--repo_env=LOCAL_TOOL_DIR=` to test checkout changes.

With no setting, cache targets write to `~/.cache/alwaldend/tools`.
Pass `-- --directory /absolute/path` to override a single write. Only use
trusted cache directories. The wrapper still gets configuration and data
from the checkout. Selection does not compare versions. Refresh related
tools together after a protocol change.

`//tools/al:cache` refreshes the AL binary for Bazel. The separate
`//tools/al:install` command installs the shell command in `~/.local/bin`.

If a cache entry loses read permission, rerun its cache target. The
installer refreshes a hidden `.<name>.repair` file so Bazel notices the
replacement without reading the damaged file. If you corrected permissions
by hand, run `bazel query --repo_env=LOCAL_TOOL_DIR= '@local_tools//:all'`
once to clear the previous lookup before using the configured directory again.

## Declare a binary

Add the installed basename and the selected target to the
[tools module](../include.MODULE.bazel). The declaration includes the binary in
`//tools/local_tools:cache` and registers its toolchain ahead of the source fallback.

```starlark
local_tools.binary(
    name = "vault-login",
    target = "//tools/vault/login:vault_login",
)
```

In that target's BUILD file, point `src` at the source executable. It can
remain private. Set `install` to choose another installer target name when
the package has multiple tools.

```starlark
load("//tools/local_tools:defs.bzl", "local_tools_binary")

local_tools_binary(
    name = "vault_login",
    src = ":login_bin",
)
```

Use `:vault_login` in the wrapper and `:login_bin` in source tests.
[Certificate login](../vault/login/README.md) also uses AL during the build.
AL's `exec_type` supplies its existing execution toolchain only for data
wrapped with `local_tools_data`. Runtime source binaries build for the target
platform. The normal AL execution toolchain stays registered for all other
configuration actions.

## Verify the wrappers offline

Run this from the workspace root with a disposable directory. Certificate
login should select three distinct host tools. The shared Vault and Forgejo
wrappers should select six. The Terraform command should select those six
plus `terraform-runner`. None of the queries should show Go or LLVM toolchains.

```sh
dir="$(mktemp -d)"
bazel run --repo_env=LOCAL_TOOL_DIR="$dir" //tools/local_tools:cache
bazel run --repo_env=LOCAL_TOOL_DIR="$dir" //tools/vault/login -- --help
bazel cquery --repo_env=LOCAL_TOOL_DIR="$dir" \
  'filter("([.]host$|llvm|go_sdk|@rules_go)", deps(//tools/vault/login:login))' \
  --output=label | cut -d' ' -f1 | sort -u
bazel cquery --repo_env=LOCAL_TOOL_DIR="$dir" \
  'filter("([.]host$|llvm|go_sdk|@rules_go)", deps(set(//:vault.status //tools/fj //tools/forgejo)))' \
  --output=label | cut -d' ' -f1 | sort -u
bazel cquery --repo_env=LOCAL_TOOL_DIR="$dir" \
  'filter("([.]host$|llvm|go_sdk|@rules_go)", deps(//tools/al:tf.plan))' \
  --output=label | cut -d' ' -f1 | sort -u
```

Move `vault-login` out of the directory and repeat the help command to
exercise partial fallback. Restore it with the installer and repeat the
query. With `--config=ci` or `--config=release`, the query should show
compiler dependencies and no installed tools.
