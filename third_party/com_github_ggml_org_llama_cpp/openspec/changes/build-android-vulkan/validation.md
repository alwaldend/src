Built the plugin in a Linux sandbox. The shared object exports
ggml_backend_init and links libvulkan.so. The packaged notices include
the Khronos Group copyright.

Bazel reported eight ARM64 C++ compile actions and one plugin link action.
An isolated comment change in ggml-vulkan-debug.cpp ran one compile action
and reused Shaderc. All plugin load segments have 16 KiB alignment.
