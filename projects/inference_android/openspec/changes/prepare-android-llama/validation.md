The Android runtime alias was absent before the split. Bazel resolved the
server, source, Vulkan headers, license, NDK and ARM64 platform after the
change. All 13 shared libraries reported AArch64. The signed launcher APK
contained the drawables and network policy. Its manifest did not reference
the policy or request internet access. No native libraries or GGUF files
were bundled.

The registered NDK initially lacked an ndk-build target. The patch exposes
the build scripts, toolchain, notices and Shaderc sources in that repository.
Built the shader generator, Android inputs and existing deployment targets.
The deployment extension is unchanged from the base branch.
