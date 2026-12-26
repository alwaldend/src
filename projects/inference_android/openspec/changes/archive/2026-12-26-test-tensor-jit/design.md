Share the host app’s Android and Kotlin libraries. LiteRT-LM 0.21.0 passes
the dispatch path through its Android JNI binding but leaves the compiler
path unset. Use LiteRT directly to set both paths and request only the NPU.

Stream the selected graph to a temporary file. Read the section offsets
from the LiteRT-LM v1 header and tensor names from the TFLite signature.
Skip execution if the runtime reports CPU involvement. A zero-input decode
checks execution without sampling or tokenization. Device logs are needed
to confirm compilation and Tensor dispatch.
