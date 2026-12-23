## Why

The Vulkan backend belongs with the pinned ggml sources and ABI.

## What Changes

Move the Android plugin build from the app into the llama.cpp dependency
package. Publish the shared library and notices for APK packaging.

Use the registered ARM64 C++ toolchain for individual compilation and linking.
Generate shader sources and notices independently.
