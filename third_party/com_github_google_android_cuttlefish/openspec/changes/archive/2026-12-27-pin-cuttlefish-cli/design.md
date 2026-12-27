## Context

Google distributes the client in a compressed tar archive inside a Debian package.

## Goals / Non-Goals

Provide a runnable client. Host installation and setup are separate operations.

## Decisions

Use the binary toolchain's download and extraction actions. Expose the
resolved executable under the name `cvd` because upstream selects the
command by the name used to invoke it.

## Risks / Trade-offs

A changed package layout or command name can break dispatch. Verify the
selected executable against the release and exercise its version command.
