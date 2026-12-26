## Why

Clusters on the DC1 network use their gateway for DNS and the same
internal CA for image pulls from Forgejo. Callers currently repeat both
Talos patches.

## What Changes

Default the resolver to the network gateway and enable Forgejo registry
trust on every node. Let callers override or omit each setting.

## Capabilities

### Modified Capabilities

- `project-tf-modules` supplies shared node network defaults before caller patches.

## Impact

The Talos module packages the existing public server CA. Callers with
their own resolver patches can opt out of the default nameserver list.
