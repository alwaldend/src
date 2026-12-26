## Why

Secure1 reserves the full 16 GiB even when idle. Its Xen balloon driver
allows the host to reclaim memory during contention.

## What Changes

Set the runner's dynamic range to 4–16 GiB in its existing VM module call.

## Capabilities

- Modify `development-deployment` to specify the runner memory range.

## Impact

Only secure1's minimum changes. Keep the CPU, disks and Bazel budgets.
