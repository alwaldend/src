# Forgejo upgrade acceptance

Run `bazel test //projects/ansible_collection/test/forgejo_upgrade:upgrade_test`.
It executes the packaged role with real pinned Forgejo 15.0.3 and 17.0.1,
disposable SQLite databases and local HTTP/Git operations. The bounded
`systemctl` fixture starts only its private processes, never the host manager.

Eight scenarios cover upgrade and removed-tree restoration, explicit backup
validation and configuration changes, unchanged permission repair, downgrade
rejection, and drain/archive/marker/version/doctor failures. The restore case
includes explicitly declared external repositories, storage, token and Git-home
state, an empty directory and retained root metadata. It also creates a new
organization repository after restoring the old version.

The role does not infer persistence paths or support implicit relocation.
Parser-specific quoting, storage-discovery and path-exchange cases were removed
with that implementation. Caller-declared roots and the configured SQLite file
are authoritative. The supplied template owns its SQLite/HTTP schema; literal
key bindings are still guarded, including rejection of interpolation. The
restore case retains case-distinct and overlapping roots. Scenario failure cases and decisions live in the active
[change](../../openspec/changes/archive/2026-12-23-complete-forgejo-recovery-state/design.md).

Each successful scenario emits sanitized JSON in Bazel's undeclared outputs.
Generated credentials, private configuration and archives are removed during
cleanup. The signing case deploys a dedicated SSH pair, verifies an API-generated
commit with Git, repairs public content and private permissions on a repeat,
and rejects a different private key without service downtime. It requires the
host's existing modern Git and OpenSSH tools. Real systemd and cross-account
SSH/ACL transfers remain outside fixture coverage. The restore case separately
uses synthetic GPG state to verify preservation.
