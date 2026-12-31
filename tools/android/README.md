---
title: Android
description: Android
---

`packages.txt` owns the SDK and NDK package selection used by `:install` and
`:installer_tar`. The latter packages the installer and the pinned Linux x86-64
command-line tools for Ansible deployment without bootstrapping Bazel on the
remote host. It requires a host Java runtime; downloading SDK packages happens
only when the installed command runs, never in a Bazel build action.

## Native Android builds

Set `ANDROID_HOME` to the SDK root and `ANDROID_NDK_HOME` to the NDK
directory listed in `packages.txt`. To enable native Android compilation
for one build, use the root workspace's named configuration.

```sh
bazel build --config=al_android //third_party/com_github_ggml_org_llama_cpp:arm64_plugin
```

For repeated builds, add `build --config=al_android` to this checkout's
ignored `user.bazelrc`. The managed workstation and Forgejo runner already
enable the configuration in their account settings. Each host supplies
the SDK and NDK paths. Only this root workspace adds the NDK toolchain
label, so other workspaces can use the same account settings.

The installer and GrapheneBook packaging utilities can build without a
local Android installation. Android apps use the SDK toolchain registered
by `rules_android`.

## Release manifest versions

Stamped APKs use `STABLE_VERSION` for Android's version name. Build
production APKs on the weekly release branch. Their codes order releases
by ISO week and patch. Development builds use code `1`.

AL's nightly channel appends `.nightly` to the manifest package so the APK
can install alongside the weekly release. Nightly codes use the UTC date
from `STABLE_NIGHTLY_DATE` as a `YYYYMMDD` integer.

The app-owned `launcher.svg` files are rasterized by Bazel at the Android
xxxhdpi size. F-Droid extracts the launcher image from the resulting APK.

## APK signing identities

Each app's `sign_apk` target uses Android SDK signing code with its own
Vault Transit key and original public certificate. Android uses the
certificate to authenticate upgrades. The F-Droid repository key signs
the index separately.

An authorized Vault operator imports the existing RSA-4096 private keys
using the [same wrapped import procedure as the repository key](../../infra/fdroid/README.md#provision-the-transit-signing-identity).
For each AppRole, import its original `apk_signing` key into
`transit/default/keys/<approle>`. Put its unchanged PEM certificate in
the role's `apk_signing_certificate` KV entry with field `certificate`.

- Android Launcher uses `src_projects_android_launcher`.
- ActivityWatch Ingester uses `src_projects_activitywatch_ingester_android`.

Compare each certificate fingerprint with the deployed APK before importing.
After provisioning both keys and certificates, apply the app policies through
`//infra/vault/tf:tf`. The signing roles can read their certificates and ask
Transit for signatures. The original private-key entries are restricted to
operators.

## Shaderc for Android

`//tools/android:shaderc_arm64` builds the NDK's combined `libshaderc.a`
for ARM64 at API level 29 with static libc++. Set `ANDROID_NDK_HOME` to
the installation listed in `packages.txt`. The build runs locally and
uses the NDK scripts and standard shell utilities.

Use `android_shaderc` from [shaderc.bzl](shaderc.bzl) to declare a library
for another ABI or API level. Shader and application sources belong to
the downstream link action so changing them leaves Shaderc cached.

```sh
bazel test //tools/android/test/shaderc:shaderc_test
```
