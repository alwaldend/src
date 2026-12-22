The archive test initially failed with a missing target. The built archive
contains AArch64 objects and defines shaderc_compile_into_spv.

A temporary local override added a comment to ggml-vulkan-debug.cpp.
The Bazel execution log showed one C++ compile and no Shaderc rebuild.
