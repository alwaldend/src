## Why

The shared Xen Orchestra module centralizes VM defaults and memory bounds.

## What Changes

Use 1–2 GiB dynamic memory on the LAN guest and leave Yandex Cloud unchanged.

## Capabilities

Add the infra/ingress VM policy under xenorchestra-guest.

## Impact

Source migration only. Publish after the shared module lands on master.
