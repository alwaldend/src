## Release verification

The previous publisher required the operator to locate the disk and
calculate the object prefix. The release target now passes the QCOW2
disk and checksum from the same Bazel build. The local publisher tests
cover the digest in the upload and signed download paths, rejection
of stale checksums and wrong filenames, and the original path for
disks without a checksum. The release disk passed `qemu-img check`,
`sha256sum --check` and a local QEMU snapshot boot.

## Yandex Cloud

The authorized image storage apply created only the private bucket
and its KMS key. A subsequent plan reported no changes. The first
release publication returned a ready image in the `static-site` family.
The uploaded object used KMS encryption and matched the local disk
size. Hosting and DNS were unchanged. Booting the image in Yandex
Cloud remains a separate deployment step.
