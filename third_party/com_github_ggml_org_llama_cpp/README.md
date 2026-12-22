---
title: llama.cpp deployment archives
---

The [release manifest](release.json) pins one upstream llama.cpp version
for the Linux x86-64 server, CUDA libraries and browser UI. The Bazel
extension verifies the archives against their SRI digests.

Local inference packages the server and CUDA libraries for offline transfer.
Vast packages the same server and the browser UI for Ansible. The image
supplies the CUDA libraries.

The [Android dependencies](include.MODULE.bazel) use one release tag for the
ARM64 server and the llama.cpp sources used to build the Vulkan plugin.
The full app packages the MIT license, server libraries and CPU backends.
The Vulkan build uses [Vulkan-Headers](https://github.com/KhronosGroup/Vulkan-Headers)
and Shaderc from the registered Android NDK.

## Android Vulkan plugin

Build `//third_party/com_github_ggml_org_llama_cpp:android_vulkan` to generate
`libllama-vulkan.so` and `VULKAN-NOTICE`. The backend embeds ggml shaders and
links the matching ggml base library and the separately built
[Android Shaderc archive](../../tools/android/README.md#shaderc-for-android).
Bazel compiles each backend and generated C++ source with the registered
Android ARM64 toolchain. The host shader generator runs separately.
The app packages both outputs with the ARM64 server.
