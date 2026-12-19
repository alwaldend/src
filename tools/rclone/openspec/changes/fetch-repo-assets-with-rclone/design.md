## Decisions

Declare the checkout-relative path and SHA-256 SRI once per asset. The extension
and uploader use src/<path>/<unpadded Base64URL SRI>/<basename>.

Use one repository per extension tag. Probe Bazel's download cache by digest
and import a temporary local copy through the same downloader on a miss.
Only repository fetching runs rclone. Keep writer injection unchanged.

## Risks / Trade-offs

The host configuration is private. Cache and output directories can retain
assets after reader access ends. Older revisions may require local overrides.

## Verification

A local alias supplied a fixture to two repositories with the same digest.
Bazel rejected incorrect bytes, accepted the repaired file, then built the
second repository with the config and source removed, using a fresh output
base and the same download cache. The unit test covers a single transfer
across two lookups. A separate empty cache fetched the Blender scene through
a local alias with the managed remote layout.

Compared all 79 pins in 13 includes against the original SHA-256 values.
A local rclone alias exposed the new SRI keys to an empty Bazel download cache
with repository contents caching disabled. All 101,746,296 bytes matched.
A second forced fetch reused all 79 files with the configuration and source
directory unavailable. The upload test checks agreement with the extension
for nested paths, spaces, compound extensions, extensionless files and dotfiles.

The project layout and book skills now direct callers to the same upload
fields. The deployment and rclone guides cover host setup and local fixtures.

In an isolated output base, the six-cover `bucket_files` group resolved
`shadow_slave.jpg` with only that cover available. The download cache held
one cover. Removing it from the source and supplying the five others then
built the whole group. All six output hashes matched their pins.

## Bucket migration

On 2026-12-19, the approved move copied the 79 pinned assets, verified
all destinations against the original SHA-256 values and removed only the
79 previous keys. A fresh inventory found 79 new keys, zero old keys,
812 other objects and zero delete markers. All 79 destination hashes
matched again after removal. Host reconciliation remains separate.

## JSON asset manifests

One integrity object maps relative paths to SRI strings.
A generated label map lets consumers select files from one imported
repository while each file retains its own lazy repository and cache lookup.
