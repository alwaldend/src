---
name: android
description: >-
  Build, package, and publish Android apps from this Bazel monorepo. Covers
  Bazel APKs for local use and the Alwaldend F-Droid repository, plus the
  parallel Gradle build for official F-Droid submissions.
---

# Android apps in the monorepo

## Build system

Use Bazel (`rules_android` and `rules_kotlin` via Bzlmod) by default.
Require a parallel Gradle build only for submission to the official
F-Droid repository (f-droid.org).

- For local use, build and test the Bazel APK directly.
- For the Alwaldend F-Droid repository, follow the
  [APK publication workflow](../../../../infra/fdroid/README.md).
  It distributes signed Bazel APKs using the app's `fdroid/` metadata.
  Public access to a self-hosted repository does not require Gradle.
- For official F-Droid submission, follow the Gradle and fdroiddata
  instructions below.

### Bazel build

Find the app's `android_binary` in `projects/<app>/cmd/<command>/BUILD.bazel`.

```sh
bazel build //projects/<app>/cmd/<command>:<binary_target>
```

## Official F-Droid submission

### Parallel Gradle build

Use the same pinned dependencies as the Bazel build. Keep the following
inputs current for apps maintaining a Gradle project.

**Generated Gradle inputs.** A Go converter
(`tools/maven_install_gradle_converter/cmd/gradle_lock_gen`) reads the `maven_lock.json` lock file
and produces `gradle/libs.versions.toml`. Gradle owns
`gradle/verification-metadata.xml`, including plugin classpath verification.
The `al_gradle_lock` Starlark macro
(`tools/maven_install_gradle_converter/defs.bzl`) wires these through
`write_source_file`, so a Bazel test (`*_write_test`) fails when the checked-in
Gradle files go stale relative to the Bazel lock.

To regenerate after a dependency change:

```sh
bazel run //projects/<app>/gradle:update_toml_write
```

To verify freshness in CI:

```sh
bazel test //projects/<app>/gradle:update_toml_write_test
```

Regenerate verification metadata through Gradle's
`--write-verification-metadata sha256` option; see the converter README.

**Manual Gradle files.** `build.gradle.kts` and `settings.gradle.kts` are
hand-authored (not generated). They reference the version catalog from
`gradle/libs.versions.toml` and apply the Kotlin/Compose plugins. Keep the
source-set layout aligned with the Bazel source layout (`cmd/<command>/`,
`res/`, `api/`, `AndroidManifest.xml`).

### Submission metadata

- Use the Gradle parallel build for
  fdroiddata metadata (`gradle: yes` in the `Builds:` entry).
- The app must have real `versionCode`/`versionName` values (not placeholders)
  and a Fastlane metadata directory at
  `fastlane/metadata/android/<package>/en-US/` with `title.txt`,
  `short_description.txt`, `full_description.txt`, and images.
- The Fastlane metadata is required before F-Droid submission. Local build
  validation can proceed without it, but publication cannot.
- F-Droid signs every APK itself; you provide the unsigned APK built from a
  pinned commit. The Gradle build must produce a working, reproducible APK.

### Local F-Droid build check

Use the [F-Droid wrapper](../../../../tools/fdroid/README.md) for a local `fdroidserver` environment. Keep
the fdroiddata checkout and generated APK under ignored `out/<task>/`; never
place scratch fdroidserver state in the app source tree.

1. Create `out/<task>/fdroiddata/{metadata,build,tmp,unsigned,repo}` and
   `config.yml` pointing `sdk_path` at the local Android SDK. Resolve
   `jdk_path` from the rules_java remote JDK consumed by
   `//tools/gradle:gradle-wrapper` so the Bazel-pinned JDK remains the only
   build input.
2. Create a metadata YAML whose `Repo` points to a Git repository containing
   the app and whose `Builds.commit` is a real commit in that repository.
3. Initialize and commit the fdroiddata metadata in Git. fdroidserver derives
   reproducibility metadata from Git and fails if the metadata is untracked.
4. Run the build from `out/<task>/fdroiddata`:

```sh
bazel run //tools/fdroid:fdroid_wrapper -- readmeta
bazel run //tools/fdroid:fdroid_wrapper -- build <package>:<versionCode> --on-server --no-tarball
```

Do not debug local fdroidserver failures by repeatedly inspecting vendored
fdroidserver internals. First validate the four local prerequisites: metadata
parses, `Repo` is a real Git repository, `commit` exists, and fdroiddata is a
Git repository containing the metadata commit.

fdroidserver scans `<subdir>/build/outputs/apk/release/` for the unsigned APK.
When the Gradle application module is a subdirectory, add a `Copy` task that
publishes `*.apk` from `app/build/outputs/apk/release/` to the equivalent
directory under the metadata `subdir`, and finalize `packageRelease` with it.
Release `lintVital` can resolve AGP toolchain dependencies that are absent
from the shared lock; set `lint { checkReleaseBuilds = false }` for the
F-Droid release path unless those toolchain artifacts are intentionally added
to `verification-metadata.xml`.

## Local validation

### Manual instrumentation smoke test

Use `//projects/<app>/test:<app>_smoke_test` as a manual instrumentation test
when rules_android Bzlmod cannot provide `android_device`. It installs the
Bazel-built APK on an already running device or emulator, starts the launcher
activity, waits, and verifies that the process is still alive. Run it
explicitly:

```sh
bazel run //projects/<app>/test:<app>_smoke_test
```

Do not run it as a CI test; it requires local Android platform tools and a
connected device. Add one per Android app before F-Droid submission because
`build_test` does not prove that the installed APK starts successfully.

### Debug vs release APK signing for Gradle projects

`assembleRelease` produces an unsigned APK that Android refuses to install
outside the F-Droid build server (which signs it server-side). Use
`assembleDebug` for local device and emulator testing; Gradle signs the debug
APK with the debug keystore so it installs directly.

```sh
bazel run //tools/gradle:gradle-wrapper -- assembleDebug
```

Run this from the app project directory with `ANDROID_HOME` set to the local
Android SDK. The debug APK lands at
`app/build/outputs/apk/debug/app-debug.apk`.

### Troubleshooting "App not installed"

Inspect the actual installation error before choosing a remedy. A signature
mismatch with an existing install requires a compatible signing key or a
separate test installation, such as another application ID or disposable
device. Uninstalling can delete application data; obtain explicit approval
for that removal and address any required backup before running
`adb uninstall <package>`.

Other causes to check:

- **Unsigned release APK** — see the signing section above; use the debug
  variant for local installs.
- **ABI mismatch** — the APK may lack a native library for the device's CPU.
  Check with `aapt dump badging app.apk | rg native-code`.
- **Insufficient storage** — check `adb shell df /data`.
- **Corrupt APK** — verify it parses: `aapt dump badging app.apk`.
- **Unknown sources** — enable "Install unknown apps" for your file manager or
  adb source in Settings → Apps → Special access.

Watch `PackageManager` errors while attempting the install:

```sh
adb logcat | rg 'PackageManager|INSTALL_FAILED'
```

## Standard repo practices

- Put Android application source under `projects/<app>/cmd/<command>/` with
  resources in `projects/<app>/res/`, schemas in `projects/<app>/api/`, and
  the manifest at `projects/<app>/`.
- Keep the `android_binary` target in `cmd/<command>/BUILD.bazel` with a
  `build_test` for CI verification.
- Declare Maven dependencies in the app's `include.MODULE.bazel` via
  `rules_jvm_external` and lock them in `maven_lock.json`. Regenerate Gradle
  outputs on dependency changes only for projects that maintain them.
- Add any Gradle-only build inputs under `projects/<app>/app/` and declare
  them in BUILD files so they participate in repository validation. Do not
  leave compatibility symlinks between the conventional `app/src/main/proto`
  path and the Bazel layout; the parallel Gradle build must point its
  source set at the canonical Bazel path.
- The `al_gradle_lock` macro and the `gradle_lock_gen` Go binary are
  project-owned; do not create a shared Android tooling project for this.
- Android packages require a runtime smoke test before submission. Run the
  Bazel unit tests for repository behavior and install the built APK on an
  Android device or emulator, launch its launcher activity, and confirm the
  app starts without crashing. `build_test` proves the target builds; it does
  not prove the APK works.
- Gradle-generated `verification-metadata.xml` is
  excluded from Prettier by filename glob because its exact formatting is
  owned by Gradle.
