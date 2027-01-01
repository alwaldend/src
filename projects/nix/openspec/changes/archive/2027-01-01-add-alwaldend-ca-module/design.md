## Context

The Nix flake is rooted at `projects/nix`. The public certificate
snapshot lives outside that directory.

## Goals / Non-Goals

Keep trust opt-in for NixOS consumers and independent of the board.
Leave client credentials, UEFI signing and host trust unchanged.

## Decisions

Use `security.pki.certificateFiles` to extend the NixOS trust bundle.
The server chain contains the root, so a separate root copy would
duplicate it. Use the same Bazel source synchronization rule as the
Alwaldend server CA Kustomization to keep the flake self-contained.

## Risks / Trade-offs

The generated copy must track CA rotation. The Bazel comparison checks
for drift and the Nix check verifies trust in the built system.
