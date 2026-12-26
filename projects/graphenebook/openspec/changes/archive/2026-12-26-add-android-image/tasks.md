## 1. Image build

- [x] 1.1 Share product settings with the graph and declare both image outputs.
- [x] 1.2 Check image formats and document the development build.

The fixture exercised both image goals and artifact export. The initial
reduced checkout lacked the Virtualization product makefile.

## 2. Complete checkout

- [x] 2.1 Select a compatible x86-64 product and test it against all locked projects.
- [x] 2.2 Verify the completed system and vbmeta images.

The 1,062-project checkout reached the installed file comparison after
186,466 Ninja actions. The GSI patch now follows GrapheneOS's installed
package selection.

The first successful format test missed a mismatch between the board's
RSA-2048 system descriptor and Soong's RSA-4096 system signature. After
aligning the board with Soong's test key, the eight-job build passed the
chained signature and system hash tree checks. All 214 installed APK,
APEX and JAR archives passed CRC checks. The image was not booted.

A fresh Bazel server resumed the build with 34,901 of 191,408 actions
remaining after a JVM crash. A damaged Bluetooth archive required
regeneration of its affected intermediates. The packaged APK matched
the regenerated file. Investigate host stability if the unrelated
compiler crashes recur and verify an independent build before release.

## Archive review

The shared product builds system and vbmeta images. Commit cfc3ef96d records
the full 1,062-project build and AVB checks. Desktop boot is separate.
