## SDK discovery on Linux x86-64

The SDK test initially failed because the package was absent. The pinned
wrapper now imports, includes its terms and reports no SDK path by default.
The opt-in test fails without the compiler.

Tested the local archive path with an isolated shared library fixture under
`google_tensor_ml_sdk/liblitert_plugin_compiler.so`. The loader opened it
through the SDK path. A mismatched digest, missing library and invalid shared
object failed. The fixture checks packaging and loading only. No Google beta
compiler was available for model compilation or Pixel execution.

The uv-locked source distribution failed to build without a compiler
location. Setting `SKIP_SDK_DOWNLOAD=1` let the wheel build from the locked
source. Repeated the discovery and local loader checks against that wheel.

## Private compiler URL

A loopback HTTPS server served the same test archive at a URL with a dummy
query token. The URL-only configuration initially failed the local path
requirement. With curl reading a private file, the loader passed. Changing
that file to HTTP or an expired link failed. A wrong or missing checksum
and two simultaneous sources also failed. The dummy token did not occur in
the checked Bazel Java log, repository marker or test output. The original
local archive still passed. No private Google URL was used.
