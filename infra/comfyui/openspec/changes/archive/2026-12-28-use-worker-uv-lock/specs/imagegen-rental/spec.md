## ADDED Requirements

### Requirement: Native Python locks for the GPU worker

The worker SHALL package its Python dependencies from native uv locks for Linux AMD64 and Python 3.12. The build SHALL retain separate CUDA and PyTorch layers and isolate RES4LYF from profiles that omit it.

#### Scenario: Build the pinned worker

- **WHEN** Bazel builds the worker from the checked-in locks
- **THEN** the image contains the selected CUDA 13 runtime and profile dependencies without installing packages at startup
