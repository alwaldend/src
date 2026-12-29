## Why

A fresh deployment has no personal web login. A queued evaluation can also outlive the controller's Vault session. Worker restarts can preserve a partial workflow, and a second market search can invalidate the approved offer.

## What Changes

- Separate evaluation authentication from personal rental state.
- Keep the approved offer stable and publish editable assets atomically.

## Capabilities

### New Capabilities

### Modified Capabilities

- `evaluation-deployment` authenticates each evaluation independently.
- `imagegen-rental` retains the approved selection and recovers interrupted asset installation.

## Impact

ComfyUI evaluation launchers, worker image and Terraform configuration. No live operations.
