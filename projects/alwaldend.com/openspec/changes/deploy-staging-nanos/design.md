## Context

The staging Pages build and the local Nanos server already exist.

## Goals / Non-Goals

Reuse the staging render and isolate public certificate state. Leave production routing unchanged.

## Decisions

Use a dedicated Yandex VM with a replaceable boot image and retained labeled TFS disk. Use public ACME without a Vault binding. Keep Pages as a rollback target.

## Risks / Trade-offs

Image import and virtio support require a live boot check. Verify the origin before redirecting staging DNS and check HTTPS after propagation.

## Verification and recovery

A staging archive originally used a different root from the embedded server.
The guest package now supplies the expected root. A second boot with an empty
OPS workspace failed the marker check because OPS treated the label as a host
share. The builder creates a local seed before packaging and verifies the
mount with an isolated QEMU boot. A separate boot with the original seed also
passed. Each cloud replacement retained the same state disk.

The cloud's static address quota was full. The site owns the guest and the
origin record in its own folder. The initial transfer bucket under Download
was removed empty. The first routing attempt was rolled back to Pages when
the origin timed out. Check the listener directly before any further cutover.
