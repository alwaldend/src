## ADDED Requirements

### Requirement: Run ComfyUI with CUDA 13

The worker SHALL provide CUDA 13.0 builds of PyTorch and torchvision and keep the existing profile catalog.

#### Scenario: Load the worker offline

- **WHEN** a worker is inspected without a GPU or a network
- **THEN** PyTorch SHALL report CUDA 13.0 and both torchvision and the ComfyUI backend SHALL load
