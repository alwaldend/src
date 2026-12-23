The library builds with the Tensor compiler, dispatch library and LiteRT
runtime. The host app owns the APK test. The graph test checks extraction, invalid
offsets, truncation and signatures with distant vtables.

The initial prefix mapping missed a shared vtable after the weights in
Google's LiteRT-LM v0.21.0 test_lm_multi_prefill.litertlm file. The corrected
reader found the 15 inputs and 13 outputs of its decode signature.

No Pixel was connected. Use the README procedure to verify on-device JIT,
dispatch and decode. The Gemma checkpoint requires Hugging Face access.
