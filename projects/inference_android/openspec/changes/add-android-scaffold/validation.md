The smoke test initially failed to build because the APK target was absent.
The signed Bazel APK installed and launched on an Android 15 x86-64 emulator.
UI Automator found the activity package and the app name. The packaged
manifest requested no permissions. The archive contained no native libraries
or model weights.
