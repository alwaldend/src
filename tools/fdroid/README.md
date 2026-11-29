---
title: F-Droid
description: Pinned fdroidserver environment for local F-Droid build testing
statuses:
  - active
languages:
  - python
tags:
  - android
  - fdroid
---

Pinned `fdroidserver` environment for local F-Droid builds. The wrapper
provisions an isolated Python virtualenv and delegates to `fdroid`. Use
`//tools/gradle:gradle-wrapper` for the Android app's Gradle build; this tool
also prepares repository metadata and signs repository indexes.

The Bazel repository macro lives in [defs.bzl](defs.bzl). The Go wrapper and
its repository signing implementation live in `cmd/fdroid_wrapper`.

The repository key initializer in `cmd/initialize_key` creates a PKCS#12 key
and writes it to Vault with create-only semantics. The calling infrastructure
package supplies the Vault identity, secret path, and certificate subject. Bazel provides
`keytool` from the pinned Java runtime. See the [repository signing
command](../../infra/fdroid/README.md#sign-a-repository-update) for release
preparation.

## Usage

```sh
bazel run //tools/fdroid:fdroid_wrapper -- readmeta
```

Run from an F-Droid data directory inside the worktree containing `config.yml` and `metadata/`.
Caches go under the workspace's ignored `out/` tree.
