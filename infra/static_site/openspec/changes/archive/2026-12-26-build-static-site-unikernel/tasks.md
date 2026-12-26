## 1. Server

- [x] 1.1 Test private file delivery, config, metadata credentials and the ACME cache with local fixtures.
- [x] 1.2 Move and rewrite the server in Go using separate config, content and state buckets and no admin API.

## 2. Image

- [x] 2.1 Build the server as a static executable and package the single Nanos disk.
- [x] 2.2 Verify the disk, boot it in isolation and document the artifact and cloud checks.

## 3. Sandboxed build

- [x] 3.1 Declare the disk and checksum as sandboxed, offline build outputs.
- [x] 3.2 Boot a snapshot in a separate test and check the declared checksum.

## 4. Per-site releases

- [x] 4.1 Verify allowlisted hosts, release isolation, promotion, failure recovery and rollback.
- [x] 4.2 Poll a pointer per site and document publication without deploys or guest writes.

## 5. File cache

- [x] 5.1 Test cache hits, response headers, isolation, bypasses and eviction.
- [x] 5.2 Cache complete small objects and verify concurrent reads under the race detector.
- [x] 5.3 Read and validate all cache limits from the startup configuration.

## 6. Reusable image build

- [x] 6.1 Move single-disk packaging and checksumming into `tools/ops`.
- [x] 6.2 Check a second output name and boot the site image without a profile-specific disk name.

## 7. Canonical hostnames

- [x] 7.1 Accept configured aliases for TLS and redirect directly to an existing site, preserving escaped paths and queries.
- [x] 7.2 Report storage failure categories without printing raw errors or credential material.
- [x] 7.3 Exercise the VM service account IAM token endpoint and verify authenticated storage reads and certificate storage.

## Archive review

The boot fixture checks disk integrity and startup retries. Server tests cover
token handling, host-specific releases, redirects and bounded caching.
