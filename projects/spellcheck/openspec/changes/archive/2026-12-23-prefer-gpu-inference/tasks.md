## 1. Backend selection

- [x] 1.1 Test GPU success, CPU fallback, failure propagation and labels.
- [x] 1.2 Initialize the shared engine and retain its backend in statistics.
- [x] 1.3 Verify the Android build and exercise local inference.

Unit tests exercised GPU selection, CPU retry and propagation of a CPU
failure. On the Android 15 emulator, LiteRT reported no OpenCL support
and no WebGPU adapter. Gemma 4 E2B then corrected "She hav a catt." to
"She has a cat." The result displayed CPU, 2.0 s, 6 tokens and 12.0 tok/s.
Hardware GPU execution remains unverified.
