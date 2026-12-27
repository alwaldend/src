## Context

The Android launcher calls an absolute path when run directly.

## Goals / Non-Goals

Make the CLI available to developers without changing the host or rebuilding Android.

## Decisions

Alias the repository dependency and exercise the alias in a manual test.

## Risks / Trade-offs

The CLI creates state under `/var/tmp` even for help. Run the test with
a temporary mount there. Launching the guest still requires host setup.
