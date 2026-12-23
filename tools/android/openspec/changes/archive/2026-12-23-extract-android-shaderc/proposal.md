## Why

Compiling the NDK Shaderc archive for every change to ggml slows Android builds.

## What Changes

Build libshaderc.a in a separate Bazel action with only NDK and Android
configuration inputs. Provide an ARM64 target for Android 10 and later.
