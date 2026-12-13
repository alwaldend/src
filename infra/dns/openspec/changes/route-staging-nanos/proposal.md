## Why

The website deployment needs control of production and staging routing.

## What Changes

Move website records to project state and route both staging DNS views to the website's delegated Yandex hostname.

## Capabilities

### New Capabilities

- `staging-routing`: route staging independently of the apex.

### Modified Capabilities

- `infra-dns`: permit independent website routing at the apex.

## Impact

Add the public staging delegation and update the staging alias in both views.
