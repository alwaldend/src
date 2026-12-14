## Decision

Use the stable 5.3 series for the shared toolchain. The existing distribution
mirror carries the Linux x64 build. Verify the archive against the
[publisher's SHA-256 list](https://mirror.blender.org/release/Blender5.3/blender-5.3.1.sha256).

## Compatibility

The Media donor audit checks the running Blender version. Derive the expected
version from the toolchain lock so future upgrades keep the check in sync.
Run the audit against the unchanged donor and keep its existing privacy and
geometry checks.
