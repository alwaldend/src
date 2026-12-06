## Context

Migrate image_gen to the shared Terraform and Ansible implementations through its existing ComfyUI adapters.

## Decisions

Keep runtime-specific behavior in adapters. Preserve the existing ComfyUI configuration and deployment lifecycle. Validate with offline fixtures.
