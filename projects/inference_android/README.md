---
title: Inference Android
description: Local language model inference on ARM64 Android devices
statuses:
  - active
---

Inference Android is a project to run language models locally on Android
phones. The first goal is to let users choose a GGUF model, download it
once and chat offline using llama.cpp and its built-in Llama Chat interface.

The planned app targets ARM64 devices running Android 10 or later. It will
use the CPU or Vulkan where available. Which models fit depends on the
phone's available memory and storage.

## Build and test the launcher

The current APK opens a Material 3 screen showing the app name. Model
downloads and inference are still in development.

```sh
bazel build //projects/inference_android/cmd/inference:inference_binary
bazel test //projects/inference_android/...
```

Set `ANDROID_HOME` and connect a test device or emulator. The smoke test
installs the APK, starts the activity and checks the screen. Use a separate
test device if you already have the full app installed. Both builds use
the same application ID.

```sh
bazel run //projects/inference_android/test:inference_android_smoke_test
```
