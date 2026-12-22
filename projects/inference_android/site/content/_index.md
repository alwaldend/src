---
title: Inference Android
linkTitle: Inference Android
description: Download a language model and chat locally on an ARM64 Android phone
layout: landing
date: 2026-12-21
# Generated from project README by //tools/repo_quality:inventory_update.
statuses:
  - active
languages:
  - java
  - kt
tags:
  - ai
  - android
---

The [full app](https://forgejo.alwaldend.com/alwaldend/src/pulls/347) brings the llama.cpp server and Llama Chat to the same phone.
Choose a small quantized model and download it over
Wi-Fi. The app runs on the CPU and offers Vulkan when llama.cpp detects a GPU.

The app is experimental. It targets ARM64 devices with Android 10 or later.
It has been tested on an Android 15 emulator.

[Build and usage instructions](/docs/projects/inference_android/)
