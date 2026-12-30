## 1. Transfer ownership

- [x] 1.1 Move the video package, its specification and its history.
- [x] 1.2 Update the asset declarations, root module and desktop guide.

## 2. Verify the move

- [x] 2.1 Render and test the video at its new label.
- [x] 2.2 Verify the landing stays unchanged and the former package is gone.

## Verification

The former label was absent at the new location before the move.
The new render and site tests passed after granting the video package
access to the HyperFrames tools. All four source digests matched.
The VP9 and Opus stream hashes matched the previous export. The desktop
guide lists the new labels. The landing content and its package are
unchanged and the built landing contains no player or video file.
