## Why

Flux needs the current dev1 LAN address to restrict its Kubernetes API.

## What Changes

Grant the Flux setup package read access to the existing DNS inventory. DNS ownership and records stay unchanged.

## Capabilities

No existing capability requirements change in this workspace.

## Impact

Verify the Flux setup consumes the deployment host from DNS. No live operations are included.
