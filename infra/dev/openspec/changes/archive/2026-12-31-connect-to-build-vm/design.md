## Context

The VM address and host key can change after recreation.

## Goals / Non-Goals

Support manual builds without adding a permanent inventory entry.

## Decisions

Reuse the SSH macro and dev signer. Supply a dedicated known hosts file
at runtime and require an exact match. Disable agent authentication.

The Fedora image lacks the Python DNF bindings. Use its DNF5 command and
check installed packages before requesting changes. Use signed packages
from current Fedora mirrors without modifying system repository files.

Import just the Android tasks from the development VM role. Package the
existing SDK manager with the playbook so the rental downloads missing
packages from Google. Bazel’s small runtime lacks the Java desktop module
needed by the manager. Use Fedora OpenJDK for this step.

## Risks / Trade-offs

Verify each new identity against the authenticated cloud console before use.
