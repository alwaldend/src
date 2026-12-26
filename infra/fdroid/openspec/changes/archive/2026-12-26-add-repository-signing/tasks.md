## 1. Implementation

- [x] 1.1 Declare the F-Droid AppRole and add create-only key initialization.
- [x] 1.2 Add the repository index signing target and document its staging inputs.
- [x] 1.3 Add the tracked v2 index and static app pages.
- [x] 1.4 Validate the build and exercise signing with a disposable key.
- [x] 1.5 Move the tracked client index to `repo/` and assemble releases for the generic `/infra/fdroid/` publication path.
- [x] 1.6 Build the shared monogram as a PNG and make the Bazel signing target stage and sign a full release in one invocation.
- [x] 1.7 Stage project-owned app metadata with canonical Git source links.
- [x] 1.8 Use named signing and key initialization options and render the icon directly with pinned Chrome.
- [x] 1.9 Verify the generated key initialization launcher passes the certificate subject as one argument.
- [x] 1.10 Initialize a distinct release APK key in each app AppRole namespace.
- [x] 1.11 Sign both Bazel APKs, verify their distinct certificates, and commit the signed index data.
- [x] 1.12 Keep app versioning and APK signing with the apps and build the index from their signed packages.
- [x] 1.13 Generate releases from Bazel app targets, optional deployed APKs, and explicit local updates. Verify unchanged and conflicting versions.
- [x] 1.14 Move the Bazel API and wrapper command to their standard paths. Verify the existing Bazel entry points.
- [x] 1.15 Fetch the deployed index by default and verify the explicit local-only mode.
- [x] 1.16 Supply the configured repository URL to the public catalog.
- [x] 1.17 Document the weekly release workflow for production APKs and verify that its version code can upgrade the deployed nightly.
- [x] 1.18 Move index signatures to Vault Transit, preserve the repository certificate, and verify the release flow in isolation.

## Archive review

The sign target uses both apps’ metadata and Vault Transit. Its release
procedure checks the prior index and version codes before publication.
