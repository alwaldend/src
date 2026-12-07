## Why

The Vault provider writes endpoint metadata when updating the published
rental address. The llama AppRole could read and delete the metadata but the
provider received HTTP 403 on the metadata update during deployment.

## What Changes

Grant update access to the exact endpoint metadata path. Keep the web
login policy and endpoint data permissions unchanged.
