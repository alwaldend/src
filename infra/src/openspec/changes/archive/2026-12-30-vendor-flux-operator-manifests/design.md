## Decisions

Use the existing Bzlmod fragment and distinguish the manifest and license repositories from the binary toolchain. Pin both files to the same release. The upstream release digest and published checksum agree. The license matches the upstream source blob.

Keep the upstream bytes unchanged. The local base lists only the installation manifest. First-party overlays own deployment choices such as registry overrides.

## Verification

Run the updater and its generated tests, then render the base from tracked files. Check the version and permissions before publishing the candidate. Chart and image mirrors have independent lifecycles.
