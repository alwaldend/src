## ADDED Requirements

### Requirement: Minimal worker runtime

The worker SHALL use the shared Ubuntu base, package its pinned ComfyUI and GPU runtime explicitly and exclude model checkpoints, notebook servers and the CUDA development toolkit.

#### Scenario: Inspect a worker release

- **WHEN** a publisher inspects the Linux AMD64 image
- **THEN** its first layers SHALL match the shared Ubuntu image
- **AND** ComfyUI SHALL load without fetching application packages or starting a rental
- **AND** no layer SHALL contain a bundled model checkpoint, notebook server or the nvcc compiler

#### Scenario: Start a rental

- **WHEN** a caller launches the worker in entrypoint mode
- **THEN** the worker SHALL start its packaged OpenSSH server with the account public key before model downloads
- **AND** the rental request SHALL contain only the profile and port mappings as startup inputs
- **AND** any model credential SHALL travel with certificate delivery over verified SSH
