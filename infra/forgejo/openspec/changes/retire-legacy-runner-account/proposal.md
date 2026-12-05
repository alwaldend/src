## Why

Forgejo still has the legacy service account for the runner. The account is absent from the Vault login group that defines desired Forgejo users.

## What Changes

- Retire the Forgejo account `src_infra_forgejo_runner`.
- Retain the lifecycle guard on managed Forgejo users and preserve the current repository runner registration.

## Capabilities

The existing user and runner contracts require no specification changes.

## Impact

The retirement affects one account and its Terraform resource binding.
