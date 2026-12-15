## Local verification

- `//infra/static_site/cmd/server:server_test` exercises IMDSv2, session
  refresh, signed requests, configuration errors, file responses, redirects
  and ACME storage against local HTTP fixtures. The metadata fixture must
  return the session lifetime along with its token.
- The root Go module already selected compatible SDK versions. Using
  the older OPS module's versions would downgrade an unrelated tool.
  The manifest now exposes the existing versions directly.
- The original launcher exposed no QCOW2 output to Bazel. The boot test
  initially failed on the missing disk and checksum. The `OpsImage`
  action now declares both outputs and blocks network access.
- `bazel build --config=release //infra/static_site:build_image` passed
  with the Linux sandbox strategy. The separate `:boot_test` verified
  the checksum and booted a snapshot with one virtio disk. The guest
  acquired a DHCP address and retried configuration with egress disabled.
  The test saves the serial log in its outputs.

## Shared OPS build

Removing `RunConfig.Imagename` exposed the old builder's hardcoded raw
disk path. The shared rule assigns a temporary name and keeps the site's
existing disk and checksum labels. A second local target with a different
profile name and no `out` produced `ops_probe.qcow2` and its checksum.
Both `qemu-img check` and `sha256sum --check` passed.

## Multi-site checks

The server fixtures run two sites with the same release ID, upgrade
and roll back one, and verify that the other keeps its own content.
They cover missing or malformed pointers, missing indexes, hostname
validation, TLS name mismatches and recovery on the next poll. An
unsigned local dry run of the documented publishing commands selected
one site's release prefix and then its own pointer.

## Cache verification

A small file requested 18 times required 18 reads before caching and one
after the first complete response was cached. The test includes concurrent
GET and HEAD requests. The server tests also passed with Go's race detector.
The eviction cases vary the byte and entry limits independently in
`config.json` and confirm that omitting `cache` disables reuse.

## Rollout boundary

The local boot cannot verify Yandex image import, live IMDSv2,
KMS grants, public certificate issuance or reuse across VM replacements.
Check those during a separately authorized rollout.
