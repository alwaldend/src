---
title: F-Droid
description: Android apps distributed through the Alwaldend F-Droid repository
---

In F-Droid, open **Settings → Repositories**, tap **+**, and scan the QR code
or enter the repository address.

{{< alwaldend/fdroid_repository fingerprint="A80B9E6D1DDA2F879F9F9BE5D4BFB51604C6C2B64FA5389D47FFE0F8391D0E73" >}}

## Apps

- {{< alwaldend/fdroid_app page="/projects/android_launcher/" icon="android-launcher.png" >}}
- {{< alwaldend/fdroid_app page="/projects/activitywatch_ingester_android/" icon="activitywatch-ingester.png" >}}

## Repository signing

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

For a production deployment, select the weekly `releases/YYYY.W` branch
using the [repository release workflow](../../projects/al/README.md#prepare-source).
Run `al version show --format json` to confirm the release channel and version
before building. For a follow-up update in the same week, use the next patch
on that release branch.

Build and sign Android Launcher and ActivityWatch Ingester through their
project-owned [launcher](../../projects/android_launcher/README.md#release-apk)
and [ingester](../../projects/activitywatch_ingester_android/README.md#release-apk)
targets. The `apps` attribute of the Bazel repository rule selects app metadata
targets. Their package names and the selected signed APKs supply the
`packages` entries in the generated index.

## Sign a repository update

Pass a signed APK for each app being updated and a new output directory.
Use a JDK and Android SDK Build Tools as required by the
[pinned F-Droid wrapper](../../tools/fdroid/README.md).

```sh
bazel run //infra/fdroid:sign -- \
  --redeploy com.alwaldend.src.projects.android_launcher=out/release-apks/android_launcher.apk \
  --output-directory out/fdroid-release
```

Repeat `--redeploy` to update more apps. The target fetches the deployed index
from `repo_url` in [config.yml](config.yml) and verifies it with the Vault-backed
repository identity. It downloads and verifies the published APKs for apps
without a local replacement. A replacement must use the app's existing
signing key and a higher version code, or be the exact APK published for
that code. Identical versions and metadata leave the output directory absent.

Use `--previous-repo` to override the URL, or pass `--no-previous-repo` to build
entirely from local artifacts. Supply a `--redeploy` for every app in local-only
mode.

## Publish the public tree

The signing target generates `index-v2.json` and its signed `entry.jar`
in `out/fdroid-release/repo/`. The repository configuration, selected app
targets, and app metadata are tracked in Git.

Each app owns its F-Droid metadata in the project’s `fdroid/` directory.

Bazel renders the repository PNG from the
[shared monogram SVG](../../internal/assets/monogram_s8.svg). The PNG is a
build output and is included in the signed repository under `repo/icons/`.

Publish the output directory to `/srv/download/infra/fdroid/` under the
[download host's infrastructure publication root](../download/README.md#content-and-publication).
When the target reports a previous index SHA-256, compare it with the live
index on the destination under the publication lock before replacing the
tree. If the digests differ, regenerate from the current published index.
Clients add `https://download.alwaldend.com/infra/fdroid/repo/`. Keep the
APKs, signed entry points, and referenced files from the same signing run
together.
