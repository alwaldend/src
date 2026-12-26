## 1. Implementation

- [x] 1.1 Record behavioral failures before implementation and add the namespace support; verify relevant end-to-end and packaging checks.
- [x] 1.2 Verify both live hosts serve the published schema with its pinned checksum and preserve project serving.
- [x] 1.3 Select the publisher's explicit agent-isolation option in both wrappers and verify their packaged commands without deploying.

## Current behavior at archive

Both stores served the verified schema. The Nginx template now includes infra
alongside projects and third_party in its root listing.
