---
title: Google Tensor SDK
description: Linux x86-64 host package for LiteRT ahead-of-time compilation
---

`//third_party/com_google_tensor_sdk:sdk` exposes the
[Google Tensor SDK Python package](https://pypi.org/project/ai-edge-litert-sdk-google-tensor/2.1.5/)
to Android tooling. Version 2.1.5 follows the
[reported Tensor G4 compilation setup](https://github.com/google-ai-edge/LiteRT/issues/7598#issuecomment-4643140327).
That report covers vision models. It does not establish LLM support on Pixel 9.

The public package contains discovery code and terms. Google distributes the
compiler separately through the [Tensor SDK program](https://developers.google.com/edge/tensor-sdk).
The shared uv lock pins the wrapper. Both uv and Bazel set
`SKIP_SDK_DOWNLOAD=1` when building the wheel. Bazel places the optional
compiler next to the installed Python module in runfiles. Without it,
`get_sdk_path()` returns `None`.

## Supply the compiler

Keep the Google-provided Linux archive outside Git. It must contain
`google_tensor_ml_sdk/liblitert_plugin_compiler.so`. Set the absolute path and
the verified SHA-256 for that archive in your shell.

```sh
bazel test //tools/android/test/tensor_sdk:sdk_test \
  --test_env=REQUIRE_TENSOR_COMPILER=1 \
  --repo_env=GOOGLE_TENSOR_SDK_BETA="$GOOGLE_TENSOR_SDK_BETA" \
  --repo_env=GOOGLE_TENSOR_SDK_SHA256="$GOOGLE_TENSOR_SDK_SHA256"
```

Alternatively, have Vault render the private HTTPS download URL as a single
line in an owner-only file outside the checkout. Use curl 8.3 or newer.
Pass only the absolute file path to Bazel. Keep the URL out of the Bazel
environment, flags and repository variables because logs may record them.

```sh
bazel test //tools/android/test/tensor_sdk:sdk_test \
  --test_env=REQUIRE_TENSOR_COMPILER=1 \
  --repo_env=GOOGLE_TENSOR_ML_SDK_URL_FILE=/run/secrets/tensor-sdk-url \
  --repo_env=GOOGLE_TENSOR_SDK_SHA256="$GOOGLE_TENSOR_SDK_SHA256"
```

Choose one source. Obtain the checksum independently from a trusted source.
The downloader restricts redirects to HTTPS. Replace the file when the
signed URL expires. Access to Google's compiler still requires authorization.

The opt-in test checks discovery and loads the shared library. Only supply
a trusted archive. Bazel stores the input in its local repository cache.
The Android runtime, model conversion and
execution on the phone are separate from this host dependency.

## Replace the temporary downloader

Once we have access to Google's compiler, rewrite the download step to remove
the dependency on host curl. Check how Google authenticates downloads and
prefer Bazel's native downloader if the endpoint accepts credentials in
headers. Bazel 10.0.0rc4 logged a full signed URL on failure even with
`allow_fail = True`. Verify checksum enforcement and test that failed
downloads keep credentials and signed URLs out of logs.
