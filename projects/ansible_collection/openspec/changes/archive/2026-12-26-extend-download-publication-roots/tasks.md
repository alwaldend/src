## 1. Implementation

- [x] 1.1 Record behavioral failures before implementation and add the namespace support; verify relevant end-to-end and packaging checks.
- [x] 1.2 Verify both live hosts serve the published schema with its pinned checksum and preserve project serving.
- [x] 1.3 Create, label, and include the infrastructure publication root in deduplication.

## Archive review

The mounted storage tasks include third_party and infra in publisher ownership
and HTTP labeling. The deduplication unit covers both namespaces.
