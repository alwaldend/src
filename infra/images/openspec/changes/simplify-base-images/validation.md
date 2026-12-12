# Offline verification

The publication test uses a loopback service, an ephemeral RSA key and
the pinned AWS CLI. It verifies the uploaded bytes, signature lifetime,
image family and successful result. It also checks failed uploads, failed
operations, timeouts, non-ready images and redacted diagnostics.

The four upstream pins match the base revision. The packaged Yandex
command passes the pinned disk, Fedora family, prefix and shared bucket
name to the generic Go command. The executable rule selects the Images
account and static storage keys. An offline AL substitute verified argument
forwarding and exit status propagation. The command test uses a separate
raw disk and image family.
Both Xen Orchestra imports build. The Fedora definition uses the upstream
QCOW2 filename and preserves its checksum. The Yandex Terraform files and
Vault backend path are unchanged. The rendered Images page links to the
four definitions, storage setup and prepared template imports.

No live publication or infrastructure change was attempted. The earlier
deployment and approved cleanup are recorded in the archived
`2026-12-12-publish-fedora-with-yandex-packer` validation record.
