## 1. Implementation and verification

- [x] 1.1 Remove the installer builds and document the prepared image paths.
- [x] 1.2 Exercise private upload and import with offline service fixtures.
- [x] 1.3 Connect the direct publisher to the existing Images credentials.
- [x] 1.4 Check the targets, rendered documentation and four upstream definitions.
- [x] 1.5 Pass the Fedora settings to the shared command and remove the Python implementation.
- [x] 1.6 Move setup to yc/, publish from the Fedora definition and verify the backend and disk.
- [x] 1.7 Declare the Fedora disk and family through an executable Bazel rule and verify its launcher.

## Archive review

The Fedora Cloud publication rule uses an unmodified pinned QCOW2. ef566dcfb
records launcher testing offline.
