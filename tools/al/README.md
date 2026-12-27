---
title: Repository AL configuration
description: Shared configuration for repository command wrappers
---

The reusable executable, APIs, rules, and lifecycle skills belong to
[AL](../../projects/al/README.md). This package keeps the monorepo integration:
typed configuration targets, the explicit `//tools/al:install` entry point, and
native command tests that use AL's built-in injector.

Direct Vault, Forgejo and Terraform commands use `//tools/al:command_config`.
They can reuse cached AL for configuration generation and execution, along with
the Vault provider and four command plugins. [Certificate login](../vault/login/README.md)
uses a smaller configuration with only the Vault provider. AL tests and
components that compose `//tools/al:config` keep their source-built AL configuration.

Refresh every registered helper with `bazel run //tools/local_tools:cache`
or just AL with `bazel run //tools/al:cache`. The separate
`bazel run //tools/al:install` command updates `~/.local/bin/al` for shell
use. See [local tools](../local_tools/README.md) for cache selection.

`//tools/al:config` composes the shared authentication, Vault connection, and
plugin targets declared in this package. Components compose it with their own
small authentication and plugin-call targets. Component auth extends
`//tools/al:auth`; aggregate list ordering does not select overrides. Short declarations stay inline. Extract
local `defs.bzl` only for significant reuse or readability gains from complex
inputs; common graphs use reusable target macros directly. Injector calls use
`al_inject` with named `res_<type>` maps. Plugin executables and certificate
files are declared with Bazel labels, and their runtime dependencies propagate
through `AlConfigInfo` targets. AL loads generated JSON; no Lua configuration
sources or Lua imports are used.

The `//tools/al:tf.*` targets select Terraform commands declared here
with the public rules_terraform command maps and the generic AL wrapper. These
bindings use the shared config and explicitly select the repository root as
their Terraform working directory.

AL Terraform operation maps also use the cached `terraform-runner` when
available. Bazel supplies each command's generated configuration, pinned
Terraform CLI and provider archives. Test maps keep the bundled source launcher.
Refresh just the runner with `bazel run //tools/al:install_terraform_runner`.

Load `al_terraform_binary_map`, `al_terraform_target_binary_map`, and
`al_terraform_test_map` from `//tools/al:al_terraform.bzl` for repository
Terraform commands. Pass `configs` and `plugin_labels` directly; this integration
selects the AL wrapper once. Provider pins and operation behavior remain owned
by standalone rules_terraform. Plain offline tests can use its maps directly.

Use `al_terraform_package` from the same file for a Terraform root's command
and test maps:

```starlark
al_terraform_package(
    name = "tf",
    configs = ["//infra/example:al"],
    data = glob(["*.tf"]),
    plugin_labels = {"tf": "main"},
    providers = ["@terraform_provider_hashicorp_vault//:provider"],
)
```

It shares configuration inputs and providers between operations and checks,
preserving names such as `tf.plan` and `tf_tests.fmt_test`. Checks run directly
without AL by default; `tests_use_al = True` retains AL-wrapped checks and
inherits `configs`, independently of operation plugin selectors. `test_kwargs`
overrides check inputs, arguments, providers or selectors, including data that
omits an operational backend. `command_kwargs` overrides only operations.
`tests_name` retains custom test prefixes, and `tests = False` declares only
operations. Keep scoped operation maps and other specialized targets explicit.

Backend calls reuse `vault_tf_backend(name = ..., path = ..., labels = ...)` from
`//tools/vault/tf_backend:defs.bzl`. The shared configuration registers the
backend executable once and supplies its runtime files to component commands.

AL owns the built-in graph engine and generic resource lifetimes. The shared
configuration registers `@rules_al//plugins/vault:config`, whose executable
advertises Vault resource types in its startup response. Wrappers inherit provider runfiles
through config targets. Builtin-only command fixtures need no plugin binary;
cleanup receipts cover success, startup failure and cancellation.

`//tools/al:vault_dev_server_test` retains the isolated pinned Vault dev-server
fixture. AL's process fixtures exercise a non-Vault provider and Vault loopback
requests, proving that resource dispatch belongs to the advertised provider.

The [AL lifecycle page](../../projects/al/docs/al/lifecycle.md) owns one Mermaid
diagram with Build and Run subgraphs. `:run_lifecycle_svg` renders its source in the
repository's site theme and packages light/dark assets for that page. This
integration keeps site tooling outside the standalone AL module.
`:run_lifecycle_dark_webp` provides a dark WebP for visual inspection.
