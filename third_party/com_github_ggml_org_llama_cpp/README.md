---
title: llama.cpp deployment archives
---

The [release manifest](release.json) pins one upstream llama.cpp version
for the Linux x86-64 server, CUDA libraries and browser UI. The Bazel
extension verifies all three archives against their SRI digests.

Local inference packages the server and CUDA libraries for offline transfer.
Vast packages the same server and the browser UI for Ansible. The image
supplies the CUDA libraries.
