The Android launcher, ActivityWatch ingester and Inference Android built for
ARM64 with the Kotlin 2.3.20 compiler and matching Compose plugin. All 13
Android and Kotlin tests passed. Only the Compose compiler artifact changed
in each resolved Maven artifact set.

A standalone Kotlin source compiled against the LiteRT 2.5.0 Android classes
and Android API 36 with the resolved compiler, JVM target 21 and language
and API version 1.9. It requested Accelerator.NPU in CompiledModel.Options
and called isNonCpuFullyAccelerated inside use. This checks metadata
compatibility only. The toolchain change adds no LiteRT dependency.
