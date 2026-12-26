# llama-image Specification

## Purpose

The Linux AMD64 rental image packages the selected llama.cpp server and
matching UI for both container registries.

## Requirements

### Requirement: Package the Vast runtime

The Linux AMD64 image SHALL contain the selected llama.cpp server and matching UI and support both registry publishers.

#### Scenario: Rental startup

- **WHEN** the selected profile starts
- **THEN** the worker verifies CUDA and required profile assets before serving the UI and API on loopback

#### Scenario: Rotate the server certificate

- **WHEN** an operator supplies a replacement TLS bundle through SSH
- **THEN** the installer rejects incomplete transfers and Traefik loads the replacement without restarting inference

#### Scenario: Stop the rental service

- **WHEN** either inference or the proxy exits, or the entrypoint receives a termination signal
- **THEN** the entrypoint stops and reaps both processes before exiting
