## Context

The login wrapper uses AL to generate and read configuration. The shared
configuration also carries unrelated login and Terraform executables.
The upstream Vault CLI is independent of this path.

## Goals / Non-Goals

Reuse explicitly installed standalone binaries without needing the Go or LLVM
toolchains for a fully installed login. Leave runtime configuration, certificate
files and authentication in their existing owners. No copied runfiles, automatic
installation or changes to shared host settings.

## Decisions

Generate one toolchain per declared helper with a source fallback. Watch the
installation paths for changes. Constrain installed implementations to compatible
platforms and developer configurations. Reuse the repository installer and allow
an isolated installation directory. Give login only the Vault configuration it
needs and resolve both uses of AL consistently.

## Risks / Trade-offs

Explicit installs can lag source changes. Provide a source override and verify
refresh always builds from source. Test offline with help, synthetic inputs and
configured dependencies. Never authenticate for verification.

## Verification

The wrapper analysis test first reported unrelated Forgejo, Harbor, PVE and
Terraform backend binaries. It passes with the scoped configuration. Discovery
tests cover default and overridden directories, missing and non-executable
files, directories and missing home settings.

The three install targets wrote only to an isolated directory. The wrapped
`--help` command started the provider and reached certificate login with all
three binaries installed, with the login helper removed and with no installation.
Replacing the helper changed its help output. Running its installer again
restored the original bytes and behavior. No Vault login was attempted.

With the directory supplied through `--repo_env=LOCAL_TOOL_DIR`, the configured
dependencies of `//tools/vault/login:login` contained three installed
implementations and no Go or LLVM toolchains. CI, release, the explicit source
override and a Linux ARM target each selected all source implementations.
A fresh output base ran the wrapper with repository downloads disabled using
the shared repository cache. Only LLVM rule and registration metadata appeared
in its external repositories. The compiler distribution was absent.

## Implementation notes

The first source binding failed Bazel transitive visibility when a generated
repository depended on a private tool. Declaring the implementation with the
owning package's helper macro preserves that boundary. The failing discovery
and runfiles tests and the isolated selection checks cover the resulting design.

Review caught a platform mismatch that checking only the selected labels
missed. On an x86-64 host the original `--config=arm` source fallbacks produced
x86-64 executables. The corrected runtime toolchains build for the target
platform while AL retains its execution toolchain for config generation.
Building `//tools/vault/login`, `//tools/vault/login:helper`, `//tools/al` and
`//tools/al:vault_plugin` with that configuration succeeded and `readelf -h`
reported ARM for all four outputs. The installation guide now distinguishes
the installer directory argument from the discovery setting.
