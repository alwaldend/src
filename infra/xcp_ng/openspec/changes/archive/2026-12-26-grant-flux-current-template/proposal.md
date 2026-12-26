## Why

Flux VM creation failed because the Xen Orchestra resource set retained
the previous Talos template.

## What Changes

Apply the existing Flux template declaration without provisioning storage
for accounts whose NAS exports are absent. Retire the staging selector
after verification.

## Impact

Only the Flux template binding should change. No NAS changes, storage
creation, unrelated grants or access control replacements are in scope.
