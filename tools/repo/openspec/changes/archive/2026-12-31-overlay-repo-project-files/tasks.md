## 1. File overlays

- [x] 1.1 Exercise an overlay, local patch, invalid path and digest failure.
- [x] 1.2 Add overlay support and documentation, then run the checkout fixture.

## Verification

The local checkout fixture verified the fetched file through a Repo link,
the unchanged manifest, the digest in the checkout identity and the result
of applying a patch to the overlay. It rejected an incorrect digest, a
parent path and a dangling symlink. The GrapheneBook kernel checkout
also verified 26 overlays across two upstream revisions.
