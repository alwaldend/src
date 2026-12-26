## 1. Direct downloads

- [x] 1.1 Test cache reuse, digest rejection and upload pins offline.
- [x] 1.2 Implement lazy downloads and migrate all consumers without changing hashes or labels.
- [x] 1.3 Update documentation and validate the migrated asset set.

## 2. Logical asset paths

- [x] 2.1 Derive storage keys from checkout-relative paths and checksums and test upload and fetch agreement.
- [x] 2.2 Migrate declarations and documentation and verify all existing object keys.

## 3. SRI directories

- [x] 3.1 Pin SHA-256 SRI and use unpadded Base64URL directories with unchanged basenames.
- [x] 3.2 Test both directions, migrate the documentation and render the storage diagram.
- [x] 3.3 Verify all 79 new objects before retiring exactly their previous keys and verify the resulting inventory.

## 4. JSON asset manifests

- [x] 4.1 Load package-relative pins and validate paths and SRI values.
- [x] 4.2 Verify lazy fetching and migrate the book without changing its keys.

A local two-file manifest with an empty download cache built the selected
file with the other object absent. Only the selected repository materialized.

## Archive review

The extension fetches a requested cache miss with pinned rclone, verifies SRI
and derives immutable keys. The recorded two-file test confirms lazy
downloads.
