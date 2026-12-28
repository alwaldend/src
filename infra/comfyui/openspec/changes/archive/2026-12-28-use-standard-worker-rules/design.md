## Decisions

Use rules_python wheel targets under the worker Python version and filter their installed files with the existing Bazel library. Keep separate CUDA, PyTorch and application layers. Compare the rebuilt payload with the tested worker.
