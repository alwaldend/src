## Why

The shared Xen Orchestra module centralizes VM defaults and memory bounds.

## What Changes

Use 2–4 GiB dynamic memory and keep the 40 GiB metrics disk.

## Capabilities

Add the infra/victoria_metrics VM policy under xenorchestra-guest.

## Impact

Source migration only. Publish after the shared module lands on master.
