---
title: Inference Android
description: Run llama.cpp and Llama Chat locally on ARM64 Android devices
statuses:
  - active
---

This guide covers the [full app](https://forgejo.alwaldend.com/alwaldend/src/pulls/347).
If your build only shows the app name, it is the launcher scaffold. Its
smoke test checks the launch screen and it cannot download or run models.

Inference Android runs one model at a time on the phone. It packages the
Android build of llama.cpp with its built-in Llama Chat interface. The APK
contains no model weights. It requires ARM64, Android 10 or later and a current
Android System WebView.

## Start a chat

1. Tap **Browse models** or **Discover** to see popular models. Enter a model
   name or paste a public Hugging Face repository URL and tap the search arrow.
2. Choose a repository and select a GGUF model. Check its size and tap
   **Download and start** on Wi-Fi. Allow extra memory for Android and the
   context. Llama Chat opens after the server loads the model.
3. Tap **Stop chat** or use **Stop** in the notification. Grant notification
   permission to see that action. For offline use, select a model under
   **Downloaded** and tap **Start chat**.

Tap the model name in the chat composer to open Llama Chat's model and
reasoning controls. **All models** shows the single model served by the
running process. To change it, tap **Models** below chat, select a cached
file or search Hugging Face and confirm the switch. The back arrow keeps
the current server running. Switching stops any response in progress.

The picker, progress screen and chat controls use Jetpack Compose Material 3.
On wide screens, selection details appear beside the list. On phones, the
main action stays below it. **Performance** enables **Use Vulkan** by default when llama.cpp detects a GPU
and remembers the switch setting. Otherwise it shows **CPU only**. The status
below chat reports the GPU layer count or CPU and token progress.

For files of 4 GiB or more the picker shows available RAM. This snapshot
cannot guarantee that a model fits. By default the server requests six GPU layers when
Vulkan is enabled and uses a 2,048-token context.
Large models skip warmup and memory-map weights. The server reads supported
embedding tables on demand. Smaller models use automatic GPU fitting and a
4,096-token context.

Tap **CPU** or **Vulkan** below the model list to open **Performance** and select automatic GPU fitting, all layers or a
custom layer count. Full offload can exhaust shared memory. The default CPU
settings let llama.cpp choose threads and repack weights, with 512-token
batches and 128-token microbatches. **Low memory** uses four threads,
disables repacking and reduces those sizes to 32 and 8. **Disable reasoning**
requests direct answers from chat templates that support this option.
Settings apply to subsequent starts and persist across models.

Local model loading has no time limit. Tap **Cancel** to return to the picker.
If the Vulkan process exits while loading a local model, the app retries
once on CPU. Downloads time out after an hour without progress.
If a running server exits, use **Retry on CPU** to reopen the cached model.
After 20 seconds without progress, **Restart on CPU** ends the current response.
Neither action resends the prompt. Try a smaller model if memory is tight.

For a single GGUF of at least 32 MiB with a known revision, size and
SHA-256, the app requests up to four 8 MiB ranges at once. The progress
screen reports average MB/s. Cancel keeps the contiguous prefix. Select
the same file to resume. The app verifies the hash before making the file
available offline. If ranges are unavailable it uses llama.cpp's downloader.

Numbered GGUF parts appear as one model with a combined size. The app
passes the first part to llama.cpp, which fetches the parts concurrently
and opens them together. Keep all parts in the same snapshot. The picker
omits incomplete sets. The storage check and progress counter account for
cached parts when Hugging Face supplies their identifiers. Select the same
model again to resume a partial transfer when the host supports byte ranges.

The server listens on IPv4 loopback and requires an app-generated API key
for inference. Models and WebView history stay in app storage. Clearing
app data removes both. Selecting a downloaded model skips network lookup. Online
features of Llama Chat can still contact external services.

The upstream Android executable lacks the subprocess support required for
router mode. The Android picker queries Hugging Face for repositories and file sizes.
For server downloads it passes the selection to `llama-server -hf … -hff …` for text chat and
opens downloaded files with `-m … --offline`. Both paths share the same model cache.

## Build and verify

Set `ANDROID_NDK_HOME` to the NDK listed in `tools/android/packages.txt`
and use JDK 17 or newer. Bazel builds the shader generator with its C++
toolchain and compiles Shaderc and the Vulkan plugin locally with the NDK.

```sh
bazel test //projects/inference_android/...
bazel build //projects/inference_android/cmd/inference:inference_binary
adb install -r bazel-out/android_arm64-fastbuild/bin/projects/inference_android/cmd/inference/inference_binary.apk
```

With `ANDROID_HOME` set and one test device connected, the manual
`bazel run //projects/inference_android/test:inference_android_smoke_test` installs
the APK, grants notification permission, launches the activity and checks
that the picker appears.

On an ARM64 phone, follow the steps above and verify that the same chat
persists in airplane mode, that a new prompt receives a reply and that
folding and unfolding during a response keeps the session open.

Experimental. The Android 15 emulator ran the ARM64 server, downloaded a
model and resumed a chat in airplane mode. Foldable hardware remains untested.

## Tensor JIT experiment

The [internal Tensor library](internal/tensor_jit/BUILD.bazel) is used by
the [full app](https://forgejo.alwaldend.com/alwaldend/src/pulls/347).
Open **Performance** in Inference Android and tap **Test Tensor TPU**. Select a trusted,
uncompiled TFLite model or a LiteRT-LM v1 bundle with one TFLite model and
inline weights. Try
[Gemma 3 1B IT](https://huggingface.co/litert-community/Gemma3-1B-IT)
(`gemma3-1b-it-int4.litertlm`) as an unverified candidate. Access may require
accepting the model terms. GGUF and precompiled device variants cannot test
this path. Allow free space for a temporary copy of the graph.

The probe requests only the NPU. If LiteRT reports full non-CPU acceleration,
the probe tries one invocation of the model's `decode` signature with zeroed
inputs. The timing measures a single call, including first-run overhead.
It does not measure text quality or sustained throughput.

For hardware verification, start the following command before launching the
test. Check for Tensor compiler activity,
successful dispatch, and any CPU fallback. A listed accelerator or a fast
load alone cannot confirm JIT. Google still lists Tensor JIT as unsupported
in its [NPU guide](https://developers.google.com/edge/litert/next/npu).

```sh
adb logcat --uid="$(adb shell pm list packages -U com.alwaldend.src.projects.llama_android | cut -d: -f3)" \
  | grep -Ei 'LiteRT|Tensor|dispatch|compil|fallback|EdgeTPU'
```
