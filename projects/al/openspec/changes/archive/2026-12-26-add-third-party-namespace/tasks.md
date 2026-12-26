## 1. Implementation

- [x] 1.1 Record behavioral failures before implementation and add the namespace support; verify relevant end-to-end and packaging checks.
- [x] 1.2 Verify both live hosts serve the published schema with its pinned checksum and preserve project serving.
- [x] 1.3 Preserve agent-backed authentication for explicit identities and make agent isolation an explicit option; verify through the CLI and a local SSH endpoint.

## Current behavior at archive

Namespace tests cover third_party uploads and refusal of website operations.
SSH agent isolation remains in force. The unified release flow replaces old
upload and step semantics.
