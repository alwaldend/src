## Context

The staging Pages build and the local Nanos server already exist.

## Goals / Non-Goals

Reuse the staging render and isolate public certificate state. Leave production routing unchanged.

## Decisions

Use a dedicated Yandex VM with a replaceable boot image and retained labeled TFS disk. Use public ACME without a Vault binding. Keep Pages as a rollback target.

## Risks / Trade-offs

Image import and virtio support require a live boot check. Verify the origin before redirecting staging DNS and check HTTPS after propagation.

## Verification and recovery

The original image required a labeled seed to mount the persistent
volume. An isolated boot with the original seed passed. Each cloud
replacement retained the same state disk. The website now consumes
prebuilt staging images.

The cloud's static address quota was full. The site owns the guest and the
origin record in its own folder. The initial transfer bucket under Download
was removed empty. The first routing attempt was rolled back to Pages when
the origin timed out. Check the listener directly before any further cutover.
