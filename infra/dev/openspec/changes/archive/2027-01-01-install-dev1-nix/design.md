## Context

The [Fedora package guide](https://fedoraproject.org/wiki/Changes/Nix_package_tool)
describes the rootless installation for RPM-OSTree hosts. Dev1 runs
Silverblue with an immutable root. The Nixpkgs Bazel extension checks
for both `nix` and `nix-build`.

## Decisions

Use the workstation's RPM-OSTree backend with the same idempotent
Ansible module as the development packages role. Keep this selection
separate so it can run locally without changing other repositories
or services. Avoid a daemon, an installer script and host mount
changes.

## Risks / Trade-offs

A pending deployment can include other updates. Inspect the transaction
before installation. Verify the running CLI separately after activation.
A rootless store may require different output paths from a system store.
