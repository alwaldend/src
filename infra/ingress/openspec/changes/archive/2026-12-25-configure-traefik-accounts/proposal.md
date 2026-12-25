## Why

Ingress owns the default gateway identities. Clusters can override them.

## What Changes

Pass account suffixes through Helm values and qualify the release namespace.

## Impact

Flux installs the chart in `infra-ingress-traefik-discovery`. The accounts
`discovery-public` and `discovery-dc1` share the read-only `discovery` Role and RoleBinding.
