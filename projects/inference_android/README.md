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
