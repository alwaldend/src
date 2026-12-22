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
