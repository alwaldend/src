## Context

The existing `install_ca` Ansible role takes the root and server
intermediate certificates from `//data/ssl/alwaldend.com`.

## Goals

Provide a standalone installation command for Ubuntu and Fedora workstations.

## Decisions

- The certificate package exposes the run target and provides both certificate
  files as runfiles. The installer uses the host's distribution ID and
  installs the first certificate from each input as a separate file. The
  server CA snapshot includes its issuer chain after the server CA.
- Bazel runs as the invoking user. When started as a regular user, the
  installer uses `sudo` to restart itself with absolute certificate paths.
- Each certificate is staged beside its destination and replaced atomically.
  The installer refreshes the trust store after both replacements and on
  every rerun, including after a failed refresh. Ubuntu rebuilds the hashed
  links so a certificate replacement works even when its subject changes.

## Validation

Exercise the Bazel entry point with isolated trust stores. Check both
platform paths, installed bytes, repeat installation, rejection of an
unsupported distribution, and recovery after updater failure.
