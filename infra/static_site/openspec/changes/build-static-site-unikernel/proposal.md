## Why

The static site has a publisher and a dormant instance group. Both need
a bootable disk that can start the Go server without distributing credentials.

## What Changes

- Build a Nanos disk containing the Go server and its private object storage integrations.
- Load configured hostnames at boot and keep ACME state separate from site files.
- Switch and roll back releases independently with a pointer per hostname.
- Cache small immutable site files in memory across requests.
- Build the disk and checksum in a network-disabled Bazel sandbox.
- Boot a snapshot of the declared disk in a separate Bazel test.

## Capabilities

### New Capabilities

- `static-site-image` covers the boot image, its startup contract and local verification.

### Modified Capabilities

None.

## Impact

`tools/ops` owns the sandboxed build. The static site supplies the server,
OPS profile and boot test. Image publishing, bucket writes, instance group
rollout and DNS changes are separate operations.
