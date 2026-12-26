## 1. Local layouts

- [x] 1.1 Test the source reference and failure before login.
- [x] 1.2 Select the digest and verify the image callers.
- [x] 1.3 Support Docker Hub writer credentials for local OCI layouts.
- [x] 1.4 Select all versioned tags for one registry from a shared layout pin.

## Archive review

layoutReference uses path@digest and verifyImage checks the source before
login and the tagged destination after ORAS copy.
