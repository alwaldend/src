## Why

The shared Xen Orchestra module centralizes VM defaults and memory bounds.

## What Changes

Use 2–4 GiB dynamic memory and retain the 20 GiB system disk.

## Capabilities

Add the infra/grafana VM policy under xenorchestra-guest.

## Impact

Source migration only. Publish after the shared module lands on master.
