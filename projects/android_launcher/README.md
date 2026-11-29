---
title: Android launcher
description: Text-only Android launcher built with Kotlin and Jetpack Compose
statuses:
  - maintenance
languages:
  - kt
tags:
  - android
  - proto
---

A text-only Android launcher built with Kotlin and Jetpack Compose. It lets
you hide apps and runs without ads, tracking, or internet access.

## Links

- Source code: https://github.com/alwaldend/src/tree/master/projects/android_launcher

## Features

- Android app
- Kotlin, Jetpack Compose
- Only text
- FOSS, no ads, no internet access, no tracking, minimal dependencies
- Allows you to hide apps

## Release APK

Build from the selected `releases/YYYY.W` branch using the
[weekly release workflow](../al/README.md#prepare-source). Bazel stamps the
release version and derives its Android version code before packaging.

```sh
bazel build --config=release //projects/android_launcher/cmd/launcher:launcher_binary
mkdir -p out/release-apks
bazel run //projects/android_launcher:sign_apk -- \
  --input bazel-bin/projects/android_launcher/cmd/launcher/launcher_binary_unsigned.apk \
  --output out/release-apks/android_launcher.apk
```

The signing target uses the app's existing Vault key. The
`//projects/android_launcher:initialize_apk_key` target creates that identity
once when provisioning a new app.
