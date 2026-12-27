## Why

Email's standalone identity needs access to the existing Vault Terraform
packaging.

## What Changes

- Register the Email AppRole package in the Vault package group.

## Capabilities

The existing DNS identity requirements cover Email.

## Impact

Bazel visibility only. Email owns the role and its policy.
