## 1. Standard worker rules

- [x] 1.1 Remove the worker-specific rules and verify the image contents, catalog, node registration and offline startup.

## Verification

All 18 profiles and both archive revisions matched the prior catalog apart from the image tag. Comparing the layers found identical file contents and paths. Standard packaging normalized ordinary file permissions and retained executable modes on all nine Torch and Triton programs. The offline container accepted SSH, ran both ptxas binaries and served 690 built-in nodes. A separate CPU run registered all four required RES4LYF and IPAdapter classes.
