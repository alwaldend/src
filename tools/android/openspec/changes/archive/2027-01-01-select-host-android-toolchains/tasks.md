## 1. Implementation

- [x] 1.1 Keep explicit SDK and NDK labels available. Let hosts and command lines select the NDK toolchains.
- [x] 1.2 Test the installer and GrapheneBook without Android tools, then select the native compiler through the CLI.

## Verification

With the Android variables unset and `--nohome_rc`, the installer built
and the GrapheneBook packaging test passed. Setting only the NDK path and
passing `--config=al_android` selected the Android AArch64 C++ compiler.
