---
title: F-Droid repository signing
---

The F-Droid repository is generated and signed on a trusted publishing
machine. Vault holds the index signing identity. The resulting files can be
served over HTTPS by the download server.

## Initialize the repository key

After the F-Droid AppRole at `//infra/fdroid/approle:tf` is provisioned, run
this once on a trusted machine. Bazel supplies `keytool` from the pinned JDK.

```sh
bazel run //infra/fdroid:initialize_key
```

The command creates a password-protected PKCS#12 keystore and stores it at
`secrets/alwaldend.com/vault1/approles/src_infra_fdroid/repository_signing`.
Vault rejects this write if the entry already has a version. Preserve the key
across releases because the F-Droid client identifies the repository by its
signing certificate.

## Collect signed APKs

Build and sign Android Launcher and ActivityWatch Ingester through their
project-owned [launcher](../../projects/android_launcher/README.md#release-apk)
and [ingester](../../projects/activitywatch_ingester_android/README.md#release-apk)
targets. The signed APK manifests and project metadata supply the `packages`
entries in the generated F-Droid index.

## Sign a repository update

Pass a directory of signed release APKs and a new output directory. Use a JDK
and Android SDK Build Tools as required by the
[pinned F-Droid wrapper](../../tools/fdroid/README.md).

```sh
bazel run //infra/fdroid:sign -- \
  --apk-directory out/release-apks \
  --output-directory out/fdroid-release
```

The target stages the configuration, app metadata, and generated icon, then
signs the index with the Vault key. It writes the public files to
`out/fdroid-release/repo/` and leaves the input APKs in place.

## Commit the index and publish the public tree

Commit [repo/index-v2.json](repo/index-v2.json) for each release. This file is
the public JSON index. The signing command produces a separate `entry.jar`
that authenticates the index hash. Keep the signed JAR with the release
artifacts on the download server and copy the exact JSON bytes into Git.

```sh
cp out/fdroid-release/repo/index-v2.json infra/fdroid/repo/index-v2.json
```

The [app catalog](https://alwaldend.com/fdroid/)
is built from [Hugo Markdown](site/index.md) and links to the existing project
pages. Each app owns its F-Droid metadata in the project’s `fdroid/` directory.

Bazel renders the repository PNG from the
[shared monogram SVG](../../internal/assets/monogram_s8.svg). The PNG is a
build output and is included in the signed repository under `repo/icons/`.

Publish the output directory to `/srv/download/infra/fdroid/` under the
[download host's infrastructure publication root](../download/README.md#content-and-publication).
Clients add `https://download.alwaldend.com/infra/fdroid/repo/`. Keep the
APKs, signed entry points, and referenced files from the same signing run
together.
