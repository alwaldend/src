## Why

Flux needs the private monitoring address in its Kubernetes API allowlist.

## What Changes

Grant the Flux setup package read access to the existing DNS inventory. DNS ownership and records stay unchanged.

## Capabilities

No existing capability requirements change in this workspace.

## Impact

Verify the Flux setup consumes the monitoring host from DNS. No live operations are included.
