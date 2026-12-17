## Local verification

- `//infra/static_site/cmd/server:server_test` exercises IAM token retrieval,
  bearer authentication, configuration errors, file responses, redirects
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
  used the profile's IPv4 address and retried configuration with egress disabled.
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

## Guest identity and availability

The first AWS metadata lookup repeatedly failed on the live VM. The
GCE-compatible endpoint returned an IAM token for the attached service
account. With that token the guest read the encrypted configuration,
activated the release and persisted the first ACME certificate. No static
access key or extra disk was required.

The first guest to activate a release stopped polling about a minute
after boot. CPU usage remained high and both public ports timed out.
The replacement uses the VM clock and one Go scheduler processor with
cooperative preemption. It served both production names and then
stalled too. These adjustments alone did not resolve the failure.

The same failure recurred on `standard-v2` with DHCP. On this platform,
the image using the fixed private address served the production pages
and continued polling past the previous stall. The group and profile
use the same address. The extended offline test saw four retries in a
90-second boot. Neither the boot test nor this deployment spans a full
IAM token lifetime or certificate renewal cycle.
