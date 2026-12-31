## 1. Retrieve the archived disk

- [x] 1.1 Confirm the named target is missing and verify the upload receipt.
- [x] 1.2 Pin the image, add a manual target and document retrieval.
- [x] 1.3 Check the output bytes, source independence and wildcard selection.

## Verification

The named target was missing before this change. With the two GrapheneOS
source repositories and both manifests blocked, Bazel downloaded the
prebuilt disk. The 2,483,093,504 bytes matched the original portable
image byte for byte and passed the SHA-256 check. The cached build also
passed with `--nofetch`.

Override the image repository and the four GrapheneOS repositories with
local repositories whose requested packages fail to load. Explicit selection of the
prebuilt target reaches the failing repository. Wildcard build, test
and fetch on `//projects/graphenebook/...` all succeed.
