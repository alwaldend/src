## Context

The existing publisher accepts a local disk. The hosting root attaches
one service account to the guest and enables GCE-compatible metadata
for IAM tokens. Config and content are read-only for that account.

## Goals / Non-Goals

Build and exercise one disk locally. Keep configuration publication,
certificate issuance and cloud rollout separate.

## Decisions

- Use the repository's OPS and Nanos release with a fixed private IPv4
  address, serial output and virtio devices. The instance group reads the
  address from the same OPS profile. Keep the build independent of the operator's home.
- Use `ops_image` from `tools/ops` to package the guest executable and
  profile. It runs OPS and conversion offline in the sandbox and declares
  the QCOW2 disk and SHA-256 file. Keep the disposable QEMU boot test
  and its startup checks in the site package.
- Include public TLS roots for Object Storage and ACME. Fetch the Go server
  configuration over HTTPS at startup with the guest identity.
- Run only public HTTP and HTTPS. Read the hostname allowlist at startup.
  A site owns `sites/<hostname>/` in the content bucket. A publisher
  uploads a complete immutable release before replacing its `current.json`.
- Poll each site's pointer independently every 15 seconds. Verify the
  candidate index and switch prefixes in memory between requests. A
  failure leaves the last working prefix active for that site. Without
  a working release the site returns 503. All sites share the read-only
  guest identity, so prefixes are routing boundaries within one trust domain.
- Share a bounded least-recently-used file cache across sites. The full
  object key includes the hostname, immutable release ID and path.
  Read all three limits from `config.json` at startup. Omit the cache
  section to disable it. Keep pointers, config and certificate state
  outside the file cache.
- Replace the website-specific embedded archive server with a streaming
  Go handler. Keep site files out of the image and ACME data on S3.

## Risks / Trade-offs

A local boot can test the guest and network stack. Only a separate
Yandex rollout can establish provider compatibility, actual Object
Storage permissions and renewal of live credentials.
