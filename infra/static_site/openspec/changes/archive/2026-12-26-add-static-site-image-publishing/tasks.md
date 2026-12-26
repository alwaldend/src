## 1. Image publishing

- [x] 1.1 Test private access, storage limits and cleanup with the mock provider.
- [x] 1.2 Add the isolated storage root and connect the existing publisher.
- [x] 1.3 Document the operator workflow and verify both paths offline.
- [x] 1.4 Set default KMS encryption and verify the bucket uses its own key.

## 2. Publish the release disk

- [x] 2.1 Test the digest-based object key and rejection of mismatched disk checksums before upload.
- [x] 2.2 Pass the site disk and checksum directly to the publisher and verify the release runfiles.
- [x] 2.3 Document the publishing command and verify the authorized image import.

## Archive review

The encrypted transfer bucket expires uploads. The release target passes the
disk and checksum to the dedicated image publisher.
